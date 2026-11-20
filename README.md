# 彩華爛漫 公式サイト

チーム「彩華爛漫」の公式サイト。 https://saika-ranman.com

## 構成

```
apps/web        Astro + Tailwind CSS のサイト本体(静的出力)
apps/admin      React + MUI の管理画面。サーバーが /admin/ 以下で配信する
apps/server     Go + Fiber のサーバー。サイトと管理画面の配信、API を担当する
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

API を使うページ(推しコメ Thanks など)を手元で動かすときは、DB とサーバーも起動する:

```
docker compose up -d db                       # PostgreSQL(ホスト側は 5439 番)
cd apps/server
export DATABASE_URL='postgres://postgres:postgres@localhost:5439/saika?sslmode=disable'
go run . seed-members                         # 初期メンバーを登録する
go run . seed-sample                          # 画面確認用の架空の推しコメを入れる
PORT=8090 ADMIN_DEV_LOGIN=1 go run .          # http://localhost:8090
```

`npm run dev` のサイトは、`/api` へのアクセスを `localhost:8090` のサーバーへ流す。

テーブルの定義は `apps/server/migrations` の SQL(golang-migrate の形式)で管理し、サーバーの起動時に自動で当たる。
定義を変えるときは、既存のファイルを書き換えずに次の番号のファイルを足す。

### 管理画面

```
npm run dev:admin                             # http://localhost:3000/admin/
```

サーバーを `ADMIN_DEV_LOGIN=1` で起動しておくと、ログイン画面に「開発用ログイン」が出て、Discord なしでオーナーとして入れる。
アップロードした画像は `apps/server/uploads` に保存される。

Discord ログインを手元で試すときは、Discord の開発者ポータルでアプリを作り、OAuth2 の Redirects に
`http://localhost:3000/api/admin/v1/auth/discord/callback` を登録して、サーバーに次の環境変数を渡す:

```
DISCORD_CLIENT_ID=...                         # アプリの Client ID
DISCORD_CLIENT_SECRET=...                     # アプリの Client Secret(リポジトリに入れない)
DISCORD_REDIRECT_URL=http://localhost:3000/api/admin/v1/auth/discord/callback
ADMIN_OWNER_DISCORD_IDS=...                   # 最初のオーナーにする人の Discord ユーザー ID(カンマ区切り)
ADMIN_URL=http://localhost:3000/admin/
```

Discord でログインできても、管理画面に入れるのは「有効」な管理者だけ。初めての人は「承認待ち」で登録され、
オーナーが管理画面の「管理者」で「有効」に変えると入れるようになる。`ADMIN_OWNER_DISCORD_IDS` の人だけは最初からオーナーとして入れる。

テスト:

```
cd apps/server
TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5439/saika_test?sslmode=disable' go test -p 1 ./...
```

`TEST_DATABASE_URL` がないと、DB を使うテストは skip される。

## デプロイ

`main` に push すると GitHub Actions が型チェックとビルドを行い、Fly.io にデプロイする。
リポジトリの Secrets に `FLY_API_TOKEN`(Fly.io のデプロイトークン)が必要。

ドメインは Route 53 で管理し、`saika-ranman.com` と `www.saika-ranman.com` を Fly.io に向けている。
`www` はサーバーが `saika-ranman.com` へリダイレクトする。
