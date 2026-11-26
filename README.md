# 彩華爛漫 公式サイト

チーム「彩華爛漫」の公式サイト。 https://saika-ranman.com

## 構成

```
apps/web        Astro + Tailwind CSS のサイト本体。ページはサーバーで作る(Node)
apps/admin      React + MUI の管理画面。サーバーが /admin/ 以下で配信する
apps/server     Go + Fiber のサーバー。API と管理画面の配信を担当し、サイトのページは apps/web に作らせる(構成は apps/server/README.md)
scripts/        絵素材の変換スクリプト
Dockerfile      サイト、管理画面、サーバーをビルドして 1 つにまとめるイメージ
fly.toml        Fly.io の設定(アプリ名 saika-ranman、東京リージョン)
```


## 開発

```
npm install
npm run dev      # http://localhost:4321
npm run check    # 型チェック(サイトと管理画面)
npm run build    # apps/web/dist と apps/admin/dist に出力
```

サイトの内容(メンバー、ニュース、予定など)はサーバーの API から取るので、DB とサーバーも起動する:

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

## 保存した内容がサイトに出るまで

サイトのページは、開かれたときに apps/web(Astro のサーバー描画)が API からデータを取って作る。
作ったページは Astro のキャッシュ(`astro.config.mjs` の `cache` と `routeRules`)が覚えていて、次からはそれを返す。
管理画面で保存があると、Go のサーバーが apps/web の `/internal/revalidate` を呼び、覚えているページを全部捨てさせる。
だから、保存した内容は次に開いたときから出る。保存を伴わない変化(公開日時が来たニュースなど)は、最長 60 秒で出る。

本番では、Go のサーバーが前に立つ。API、管理画面、画像、変わらないファイルは自分で返し、ページの URL だけを
同じコンテナの中の apps/web(`SITE_URL`)へ渡す。apps/web のプロセスは Go のサーバーが起動して見張る(`SITE_COMMAND`)。
手元で同じ形を試すには:

```
npm run build
cd apps/server
PORT=8090 SITE_URL=http://127.0.0.1:4399 \
  SITE_COMMAND='HOST=127.0.0.1 PORT=4399 API_URL=http://127.0.0.1:8090 exec node ../web/dist/server/entry.mjs' \
  go run .                                    # http://localhost:8090 でサイトも開ける
```

## デプロイ

`main` に push すると GitHub Actions が型チェックとビルド、テストを行い、Fly.io にデプロイする。
デプロイのときに `./server migrate up` が流れ、テーブル定義が更新される。
リポジトリの Secrets に `FLY_API_TOKEN`(Fly.io のデプロイトークン)が必要。

ドメインは Route 53 で管理し、`saika-ranman.com` と `www.saika-ranman.com` を Fly.io に向けている。
`www` はサーバーが `saika-ranman.com` へリダイレクトする。
