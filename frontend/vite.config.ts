import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ command, mode, isPreview }) => {
	const config = {
		plugins: [sveltekit()],
		resolve: { dedupe: ['svelte'] },
		preview: { host: true }
	};
	if (command !== 'serve' || isPreview) return config;

	const env = loadEnv(mode, '..', 'TTRPG_');
	const { TTRPG_API_HOST, TTRPG_SERVER_PORT, TTRPG_DEV_PORT } = env;
	if (!TTRPG_API_HOST || !TTRPG_SERVER_PORT || !TTRPG_DEV_PORT) {
		throw new Error('Set TTRPG_API_HOST, TTRPG_SERVER_PORT and TTRPG_DEV_PORT in the root .env');
	}
	return {
		...config,
		server: {
			host: true,
			port: Number(TTRPG_DEV_PORT),
			strictPort: true,
			proxy: {
				'/api': {
					target: `http://${TTRPG_API_HOST}:${TTRPG_SERVER_PORT}`,
					changeOrigin: true
				}
			}
		}
	};
});
