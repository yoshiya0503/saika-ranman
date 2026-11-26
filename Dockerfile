# サイトと管理画面をビルドする
FROM node:24-alpine AS web
WORKDIR /repo
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/
COPY apps/admin/package.json apps/admin/
RUN npm ci
COPY apps/web apps/web
COPY apps/admin apps/admin
RUN npm run build

# サーバーをビルドする
FROM golang:1.26-alpine AS server
WORKDIR /src
COPY apps/server/go.mod apps/server/go.sum ./
RUN go mod download
COPY apps/server .
RUN CGO_ENABLED=0 go build -o /server .

# サイトのプロセスが動くときに要るパッケージだけを入れる
FROM node:24-alpine AS web-runtime
WORKDIR /repo
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/
COPY apps/admin/package.json apps/admin/
RUN npm ci --omit=dev --workspace web

# Go のサーバーが前に立ち、API と管理画面を返す。サイトのページは、同じコンテナで動かす Astro (Node) に作らせる
FROM node:24-alpine AS production
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=server /server ./server
COPY --from=web-runtime /repo/node_modules ./node_modules
COPY --from=web /repo/apps/web/dist ./web/dist
COPY --from=web /repo/apps/admin/dist ./admin
# APP_ENV=production: 起動時にマイグレーションを流さない (デプロイのときに ./server migrate up を流す)、開発用ログインを使えなくする
ENV APP_ENV=production STATIC_DIR=/app/web/dist/client ADMIN_DIR=/app/admin UPLOAD_DIR=/app/uploads PORT=8080
# サイトのプロセスは外に出さず、Go のサーバーが起動して見張る
ENV SITE_URL=http://127.0.0.1:4321
ENV SITE_COMMAND="HOST=127.0.0.1 PORT=4321 API_URL=http://127.0.0.1:8080 exec node /app/web/dist/server/entry.mjs"
EXPOSE 8080
CMD ["./server"]
