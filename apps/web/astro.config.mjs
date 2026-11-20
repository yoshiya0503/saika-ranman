// @ts-check
import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://saika-ranman.com',
  vite: {
    plugins: [tailwindcss()],
    server: {
      // 開発中は、API とアップロード済みの画像を手元の Go サーバー(apps/server)から取る
      proxy: { '/api': 'http://localhost:8090', '/uploads': 'http://localhost:8090' },
    },
  },
});
