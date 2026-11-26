// @ts-check
import { defineConfig, memoryCache } from 'astro/config';
import node from '@astrojs/node';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://saika-ranman.com',
  // ページはサーバーで作る(管理画面で保存した内容がすぐ出るように)。
  output: 'server',
  adapter: node({ mode: 'standalone' }),
  // 作ったページは覚えておいて使い回す。管理画面で保存があると、Go のサーバー(apps/server)が
  // /internal/revalidate を呼ぶので、そこで全部捨てて作り直す。
  // maxAge は、保存を伴わない変化(公開日時が来たニュースなど)が出るまでの最長の時間。
  cache: { provider: memoryCache() },
  routeRules: {
    '/[...path]': { maxAge: 60, tags: ['site'] },
  },
  vite: {
    plugins: [tailwindcss()],
    server: {
      // 開発中は、API とアップロード済みの画像を手元の Go サーバー(apps/server)から取る
      proxy: { '/api': 'http://localhost:8090', '/uploads': 'http://localhost:8090' },
    },
  },
});
