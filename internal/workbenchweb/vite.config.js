import { cp } from 'node:fs/promises';
import { defineConfig } from 'vite';

export default defineConfig({
  base: './',
  build: { outDir: 'bundled', license: { fileName: 'third-party-licenses.md' } },
  plugins: [{
    name: 'excalidraw-font-assets',
    async closeBundle() {
      await cp('node_modules/@excalidraw/excalidraw/dist/prod/fonts', 'bundled/fonts', { recursive: true });
    },
  }],
});
