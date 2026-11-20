# サイトをビルドする
FROM node:24-alpine AS web
WORKDIR /repo
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/
RUN npm ci
COPY apps/web apps/web
RUN npm run build

# サーバーをビルドする
FROM golang:1.26-alpine AS server
WORKDIR /src
COPY apps/server/go.mod apps/server/go.sum ./
RUN go mod download
COPY apps/server .
RUN CGO_ENABLED=0 go build -o /server .

# サーバーがサイトの静的ファイルも配信する
FROM alpine:3 AS production
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=server /server ./server
COPY --from=web /repo/apps/web/dist ./public
ENV STATIC_DIR=/app/public PORT=8080
EXPOSE 8080
CMD ["./server"]
