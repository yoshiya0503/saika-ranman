# 彩華爛漫 公式サイト

わいたまりーぐ参加チーム「彩華爛漫」の公式サイト。 https://saika-ranman.com

## 構成

```
apps/web        Astro + Tailwind CSS のサイト本体(静的出力)
deploy/         配信用 Caddy の設定
Dockerfile      サイトをビルドして Caddy で配信するイメージ
fly.toml        Fly.io の設定(アプリ名 saika-ranman、東京リージョン)
```

npm workspaces のモノレポ。サーバーを足すときは `apps/server` に置く。

## 開発

```
npm install
npm run dev      # http://localhost:4321
npm run check    # 型チェック
npm run build    # apps/web/dist に出力
```

## デプロイ

`main` に push すると GitHub Actions が型チェックとビルドを行い、Fly.io にデプロイする。
リポジトリの Secrets に `FLY_API_TOKEN`(Fly.io のデプロイトークン)が必要。

ドメインは Route 53 で管理し、`saika-ranman.com` と `www.saika-ranman.com` を Fly.io に向けている。
`www` は Caddy が `saika-ranman.com` へリダイレクトする。
