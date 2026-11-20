# 彩華爛漫 公式サイト

チーム「彩華爛漫」の公式サイト。 https://saika-ranman.com

## 構成

```
apps/web        Astro + Tailwind CSS のサイト本体(静的出力)
apps/server     Go + Fiber のサーバー。サイトの配信と API を担当する
scripts/        絵素材の変換スクリプト
Dockerfile      サイトとサーバーをビルドして 1 つにまとめるイメージ
fly.toml        Fly.io の設定(アプリ名 saika-ranman、東京リージョン)
```


## 開発

```
npm install
npm run dev      # http://localhost:4321
npm run check    # 型チェック
npm run build    # apps/web/dist に出力
```

サーバーを動かすとき(ビルド済みの `apps/web/dist` を配信する):

```
cd apps/server
go run .         # http://localhost:8080
go test ./...
```

## デプロイ

`main` に push すると GitHub Actions が型チェックとビルドを行い、Fly.io にデプロイする。
リポジトリの Secrets に `FLY_API_TOKEN`(Fly.io のデプロイトークン)が必要。

ドメインは Route 53 で管理し、`saika-ranman.com` と `www.saika-ranman.com` を Fly.io に向けている。
`www` はサーバーが `saika-ranman.com` へリダイレクトする。
