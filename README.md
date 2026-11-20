# 彩華爛漫 公式サイト

チーム「彩華爛漫」の公式サイト。 https://saika-ranman.com

## 構成

```
apps/web        Astro + Tailwind CSS のサイト本体(静的出力)
apps/admin      React + MUI の管理画面。サーバーが /admin/ 以下で配信する
apps/server     Go + Fiber のサーバー。サイトと管理画面の配信、API を担当する(構成は apps/server/README.md)
scripts/        絵素材の変換スクリプト
Dockerfile      サイトとサーバーをビルドして 1 つにまとめるイメージ
fly.toml        Fly.io の設定(アプリ名 saika-ranman、東京リージョン)
```


## 開発

```
npm install
npm run dev      # http://localhost:4321
npm run check    # 型チェック(サイトと管理画面)
npm run build    # apps/web/dist と apps/admin/dist に出力
```

API を使うページ(推しコメ Thanks など)と管理画面を手元で動かすときは、DB とサーバーも起動する:

```
docker compose up -d postgres                 # PostgreSQL(ホスト側は 5439 番)
cd apps/server
go run . seed members                         # 初期メンバーを登録する
go run . seed demo                            # 画面確認用の架空の推しコメを入れる
PORT=8090 ADMIN_DEV_LOGIN=true go run .       # http://localhost:8090
```

```
npm run dev:admin                             # 管理画面 http://localhost:3000/admin/
```

`npm run dev` のサイトは `/api` を、管理画面は `/admin/v1` と `/uploads` を、`localhost:8090` のサーバーへ流す。
サーバーを `ADMIN_DEV_LOGIN=true` で起動しておくと、ログイン画面に「開発用ログイン」が出て、Discord なしでオーナーとして入れる。

サーバーの構成、規約、マイグレーション、テスト、Discord ログインの設定は [apps/server/README.md](apps/server/README.md)。

## デプロイ

`main` に push すると GitHub Actions が型チェックとビルド、テストを行い、Fly.io にデプロイする。
デプロイのときに `./server migrate up` が流れ、テーブル定義が更新される。
リポジトリの Secrets に `FLY_API_TOKEN`(Fly.io のデプロイトークン)が必要。

ドメインは Route 53 で管理し、`saika-ranman.com` と `www.saika-ranman.com` を Fly.io に向けている。
`www` はサーバーが `saika-ranman.com` へリダイレクトする。
