import { defineConfig } from "vite";
import react from "@vitejs/plugin-react-swc";
import { fileURLToPath } from "node:url";

// 管理画面は、本番ではサイトと同じサーバーの /admin/ 以下で配信する
export default defineConfig({
  base: "/admin/",
  plugins: [react()],
  resolve: {
    // tsconfig.app.json の paths と同じ対応
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  server: {
    port: 3000,
    // 開発中は、管理 API とアップロード済みの画像を手元の Go サーバー(apps/server)から取る
    proxy: {
      "/admin/v1": "http://localhost:8090",
      "/uploads": "http://localhost:8090",
    },
  },
});
