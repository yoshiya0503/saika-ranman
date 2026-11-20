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

# サーバーがサイトと管理画面の静的ファイルも配信する
FROM alpine:3 AS production
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=server /server ./server
COPY --from=web /repo/apps/web/dist ./public
COPY --from=web /repo/apps/admin/dist ./admin
# APP_ENV=production: 起動時にマイグレーションを流さない (デプロイのときに ./server migrate up を流す)、開発用ログインを使えなくする
ENV APP_ENV=production STATIC_DIR=/app/public ADMIN_DIR=/app/admin UPLOAD_DIR=/app/uploads PORT=8080
EXPOSE 8080
CMD ["./server"]
