package config

import (
	"net/url"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	for key, value := range map[string]string{
		"TTRPG_SERVER_HOST": "127.0.0.2", "TTRPG_SERVER_PORT": "9111",
		"TTRPG_UPLOAD_DIR": "images", "TTRPG_DATABASE_URL": "",
		"POSTGRES_USER": "tester", "POSTGRES_PASSWORD": "a@b:/?#",
		"POSTGRES_DB": "test_db", "TTRPG_DB_SSLMODE": "require",
		"TTRPG_DB_HOST": "db.test", "TTRPG_DB_PORT": "6543",
	} {
		t.Setenv(key, value)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr() != "127.0.0.2:9111" || cfg.UploadDir != "images" {
		t.Fatal("server settings ignored")
	}
	db, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := db.User.Password()
	if db.Host != "db.test:6543" || db.Path != "/test_db" || db.User.Username() != "tester" ||
		password != "a@b:/?#" || db.Query().Get("sslmode") != "require" {
		t.Fatal("incorrect database settings")
	}
	t.Setenv("TTRPG_DB_PORT", "65536")
	if _, err := Load(); err == nil {
		t.Fatal("accepted invalid database port")
	}
	t.Setenv("TTRPG_DATABASE_URL", "postgres://external/test")
	cfg, err = Load()
	if err != nil || cfg.DatabaseURL != "postgres://external/test" {
		t.Fatal("database URL override failed")
	}
	t.Setenv("TTRPG_SERVER_PORT", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "TTRPG_SERVER_PORT") {
		t.Fatal("missing server port should report the setting name")
	}
}
