# サイトをビルドする
FROM node:24-alpine AS web
WORKDIR /repo
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/
RUN npm ci
COPY apps/web apps/web
RUN npm run build

# 静的ファイルを配信する。
# Go のサーバーを足すときは、この段を Go のバイナリに置き換えて dist を同梱する。
FROM caddy:2-alpine
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=web /repo/apps/web/dist /srv
EXPOSE 8080
