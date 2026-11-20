// @ts-check
import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://saika-ranman.com',
  vite: {
    plugins: [tailwindcss()],
    server: {
      // 開発中は、API へのアクセスを手元の Go サーバー(apps/server)へ流す
      proxy: { '/api': 'http://localhost:8090' },
    },
  },
});
