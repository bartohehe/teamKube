import react from '@vitejs/plugin-react';
import type { Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

/**
 * Vite empties dist/ before every build, which would delete dist/.gitkeep.
 * That file keeps the directory in git so the Go `//go:embed all:dist`
 * directive compiles even before the frontend is built (for example in the
 * Go CI job). This plugin writes it back as an empty asset.
 */
function keepDistInGit(): Plugin {
  return {
    name: 'keep-dist-in-git',
    apply: 'build',
    generateBundle() {
      this.emitFile({ type: 'asset', fileName: '.gitkeep', source: '' });
    },
  };
}

// The Go backend listens on :8080 (TEAMKUBE_ADDR). During development the
// browser talks only to Vite, which forwards API calls to Go. Server-Sent
// Events pass through this proxy as a normal streaming response.
const backend = 'http://localhost:8080';

export default defineConfig({
  plugins: [react(), keepDistInGit()],
  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': backend,
      '/healthz': backend,
      '/readyz': backend,
    },
  },
  build: {
    outDir: 'dist',
  },
  test: {
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
