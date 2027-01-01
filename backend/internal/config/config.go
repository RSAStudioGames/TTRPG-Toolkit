package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Host        string
	Port        int
	DatabaseURL string
	UploadDir   string
}

// Load keeps process environment variables ahead of the repository .env.
func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, fmt.Errorf("loading .env: %w", err)
	}

	keys := []string{"TTRPG_SERVER_HOST", "TTRPG_SERVER_PORT", "TTRPG_UPLOAD_DIR"}
	databaseURL := os.Getenv("TTRPG_DATABASE_URL")
	if databaseURL == "" {
		keys = append(keys, "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB",
			"TTRPG_DB_HOST", "TTRPG_DB_PORT", "TTRPG_DB_SSLMODE")
	}
	for _, key := range keys {
		if os.Getenv(key) == "" {
			return Config{}, fmt.Errorf("%s is required", key)
		}
	}

	port, err := readPort("TTRPG_SERVER_PORT")
	if err != nil {
		return Config{}, err
	}
	if databaseURL == "" {
		dbPort, err := readPort("TTRPG_DB_PORT")
		if err != nil {
			return Config{}, err
		}
		db := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
			Host:     net.JoinHostPort(os.Getenv("TTRPG_DB_HOST"), strconv.Itoa(dbPort)),
			Path:     "/" + os.Getenv("POSTGRES_DB"),
			RawQuery: url.Values{"sslmode": {os.Getenv("TTRPG_DB_SSLMODE")}}.Encode(),
		}
		databaseURL = db.String()
	}
	return Config{
		Host:        os.Getenv("TTRPG_SERVER_HOST"),
		Port:        port,
		DatabaseURL: databaseURL,
		UploadDir:   os.Getenv("TTRPG_UPLOAD_DIR"),
	}, nil
}

func readPort(key string) (int, error) {
	port, err := strconv.Atoi(os.Getenv(key))
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be a port between 1 and 65535", key)
	}
	return port, nil
}

func loadDotEnv() error {
	root, err := findRepoRoot()
	if err != nil {
		return err
	}
	envPath := filepath.Join(root, ".env")
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		return nil
	}
	return godotenv.Load(envPath)
}

func findRepoRoot() (string, error) {
	if wd, err := os.Getwd(); err == nil {
		if fileExists(filepath.Join(wd, ".env.example")) || fileExists(filepath.Join(wd, "frontend")) {
			return wd, nil
		}
		if fileExists(filepath.Join(wd, "..", ".env.example")) {
			return filepath.Clean(filepath.Join(wd, "..")), nil
		}
	}

	exe, err := os.Executable()
	if err != nil {
		return ".", nil
	}
	dir := filepath.Dir(exe)
	for i := 0; i < 6; i++ {
		if fileExists(filepath.Join(dir, ".env.example")) || fileExists(filepath.Join(dir, "frontend")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ".", nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Addr returns the listen address host:port.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}
