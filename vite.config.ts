// https://vite.dev/config/

import { defineConfig, mergeConfig } from 'vite';
import { defineConfig as defineVitestConfig } from 'vitest/config';
import react from '@vitejs/plugin-react';

// vite
const viteConfig = defineConfig({
	plugins: [react()],
});

// vitest
const vitestConfig = defineVitestConfig({
	test: {
		globals: true,
		setupFiles: './tests/setup.ts',
		environment: "jsdom",
		coverage: {
			provider: 'istanbul', // or 'v8'
			include: ['src/**/*.{ts,tsx}'],
			cleanOnRerun: true,
			reportsDirectory: './docs/coverage',
		},
	},
});

// merged
export default mergeConfig(viteConfig, vitestConfig);
