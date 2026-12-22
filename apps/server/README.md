# server

API と管理画面の配信を担当するサーバー (Go / Fiber v3 / GORM / PostgreSQL)。サイトのページは apps/web (Astro) に作らせて、そのまま返す。

## 開発

```sh
# 開発用 Postgres を起動 (リポジトリのルートで。ホストポート 5439)。止めるときは docker compose down
docker compose up -d postgres

# 起動 (開発環境では起動時に未適用のマイグレーションを流す)
PORT=8090 ADMIN_DEV_LOGIN=true go run .

# マイグレーション (スキーマの正本は migrations/*.sql。AutoMigrate は使わない)
go run . migrate up          # 未適用を全部適用
go run . migrate down        # 1 つ戻す
go run . migrate version     # 現在のバージョン
go run . migrate create add_foo_to_bars   # 次の連番で空の up / down ファイルを作る

# テスト (Postgres が起動している前提。パッケージごとに saika_test_<pkg> DB を自動で作り、毎回 migrations を流し直す)
go test ./...

# 初期メンバーを登録 (同じ slug のメンバーがいれば触らない)
go run . seed members

# 開発用の見本データ (架空の推しコメ)
go run . seed demo
```

## 構成

```
server/
├── main.go       # サーバー起動。サブコマンド (migrate / seed) は cmd/ の各パッケージへ振り分け
├── cmd/          # サブコマンドの実装 (migrate, seed)。別バイナリではなく main から呼ぶパッケージ
├── migrations/   # SQL マイグレーション (golang-migrate 形式、バイナリに埋め込み)。スキーマの正本
├── testutil/     # テスト専用 (テスト DB の作成・migrate、テスト用の設定)。製品コードからは import しない
└── pkg/
    ├── app/          # fiber.App の組み立て (composition root)。管理画面と画像の配信、サイトのページを apps/web へ渡すのもここ
    ├── config/       # 設定の一元管理 (viper)。環境変数も調整用の値もここ
    ├── constants/    # 複数のパッケージで使う決まった値 (権限、状態、Cookie 名)
    ├── database/     # 接続、migrations/ の適用、モデルとのずれ検知テスト
    ├── fiberx/       # Fiber をこのアプリ向けに拡張したもの (フレームワーク層)。業務は入れない
    │   ├── appctx/     # fiber.CustomCtx。DB() / Config() / Storage() / Discord() / CurrentAdmin()
    │   ├── binding/    # リクエストの JSON から、サーバーが決める列 (id、時刻、画像) を落とす
    │   ├── middleware/ # transaction, error, auth (RequireAdmin), canonical (www の転送)
    │   ├── pagination/ # limit / offset + X-Total-Count の一覧規約
    │   └── validation/ # 「入力が悪い」エラー型 (→ 400) と StructValidator (validate タグ、独自タグ slug / color、Normalize)
    ├── models/       # GORM モデル = API のリクエスト / レスポンス。主語がそのモデル 1 つの処理はメソッドに置く
    ├── api/          # サイト向け (/api/v1) の handlers + routes。誰でも読める
    ├── admin/        # 管理画面向け (/admin/v1) の handlers + routes
    └── services/     # 複数のモデルをまたぐ手続きや外部との接続 (fiber 非依存): 画像の保存先と縮小、Discord、ログインの記録、推しコメの集計と CSV、YouTube と配信の取り直し、公式サイトの日程の写し
```

## 規約

- **エラー**: `{"error": "message"}`。検証の失敗は `{"error": "validation failed", "fields": {"<json 名>": "<理由>"}}`。
  ハンドラは `return err` するだけで、変換は `fiberx/middleware.ErrorHandler` がまとめて行う
  (`gorm.ErrRecordNotFound` → 404、`gorm.ErrDuplicatedKey` → 409、`validation.Error` → 400)。
- **一覧**: 素の JSON 配列を返し、総件数は `X-Total-Count` ヘッダに載せる。ページ送りは `limit` / `offset`。
- **入力**: リクエストはモデルへ直接バインドする (`validate` タグはモデルに書く)。id、時刻、画像の列は `fiberx/binding` が捨てる。
  更新は `models.XWritable` の列だけを、ゼロ値も含めて書く (PUT は全項目を送る)。
- **チーム紹介**: 行が 1 つだけの表 (`about`)。`GET / PUT /admin/v1/about` で読み書きし、サイトには `GET /api/v1/about` で出す (応援の合言葉 `oshi_phrase` は、サイトのチームの「判定する文言」)。
- **画像**: `POST / DELETE /admin/v1/<resource>/:id/image` (multipart の `file`) でだけ変わる。メンバーには立ち絵 (`/members/:id/images`、複数) のほかに、トップの整列にだけ使う絵 (`/members/:id/hero-image`、1 枚。無ければ立ち絵の 1 枚目) がある。PNG / JPEG / WebP を受け付け、長辺を `image_max_edge` (既定 2000px) に縮め、まわりの透明な余白を落とした WebP にして保存する (透過は残る)。拡張子や Content-Type は信用せず、画像として読めるかで判定する。
- **トランザクション**: `/api/v1` と `/admin/v1` のリクエストは 1 つのトランザクションで包む (エラーか 4xx / 5xx でロールバック)。
  ハンドラは `appctx.From(c).DB()` で取る。外部を呼ぶルートは `app.ExternalRoutes` に列挙して外す。
- **設定**: `pkg/config.Config` に一元管理する。優先順位は 環境変数 > `config.yaml` > 既定値。
  値を足すときは `Config` のフィールドと `setDefaults` をセットで書く。
- **マイグレーション**: モデルを変えたら SQL も書く。忘れると `pkg/database` の `TestSchemaMatchesModels` が落ちる。
  開発環境は起動時に流す。本番は起動時には流さず、デプロイのとき (`fly.toml` の `release_command`) に `migrate up` を流す。

## 管理画面のログイン

Discord (OAuth2) でログインし、ログイン状態は JavaScript から読めない Cookie に持つ。

Discord の確認が通っても、管理画面に入れるのは「有効」な管理者だけ。初めての人は「承認待ち」で登録され、
オーナーが管理画面の「管理者」で「有効」に変えると入れるようになる。`ADMIN_OWNER_DISCORD_IDS` の人だけは最初からオーナーとして入れる。

| 環境変数 | 内容 |
|---|---|
| `DISCORD_CLIENT_ID` / `DISCORD_CLIENT_SECRET` | Discord の開発者ポータルで作ったアプリのもの (Secret はリポジトリに入れない) |
| `DISCORD_REDIRECT_URL` | Discord から戻ってくる URL。Discord 側の Redirects にも同じものを登録する。本番は `https://saika-ranman.com/admin/v1/auth/discord/callback`、手元は `http://localhost:3000/admin/v1/auth/discord/callback` |
| `ADMIN_OWNER_DISCORD_IDS` | 最初のオーナーにする人の Discord ユーザー ID (カンマ区切り) |
| `ADMIN_URL` | 管理画面の URL (既定 `/admin/`)。手元で `npm run dev:admin` を使うときは `http://localhost:3000/admin/` |
| `ADMIN_DEV_LOGIN` | `true` で、Discord なしでオーナーとして入れる「開発用ログイン」を出す。`APP_ENV=development` の外では起動を止める |

## 配信ポータル

メンバーのリンクに入っている YouTube のチャンネルから、配信中・配信予定・終わった配信と動画を取り、`streams` に写す。
起動したときと、そのあと `streams_sync_interval` (既定 5 分) ごとに取り直す。管理画面の「配信」から、いますぐ取り直すこともできる。

| 環境変数 | 内容 |
|---|---|
| `YOUTUBE_API_KEY` | YouTube Data API v3 のキー。無ければ取らない (配信ポータルは空で出る) |
| `STREAMS_SYNC_INTERVAL` | 取りにいく間隔 (既定 `5m`)。`0` で定期的には取らない |
| `STREAMS_PER_MEMBER` | メンバー 1 人につき、新しいほうから何本を持つか (既定 25、最大 50) |

検索 API (1 回 100 ユニット) は使わず、チャンネル → 投稿の一覧 → 動画の詳細 (それぞれ 1 ユニット) の順に取る。
メンバー 5 人を 5 分おきに取って、1 日 4,300 ユニットほど (無料枠は 1 日 10,000 ユニット)。

## リーグ戦の予定

リーグ戦の予定 (種類が「リーグ戦」) の配信の URL とゲストを、リーグの公式サイトの「日程・結果」から写す。
起動したときと、そのあと `league_sync_interval` (既定 30 分) ごとに取り直す。

- どの節の予定かは、タイトルの「第 N シーズン 第 M 節」で決める。この形でないタイトルの予定には触らない。
- 公式サイトに本配信の枠があれば、予定の URL をその枠にする (枠が立て直されたら、新しいほうに変わる)。枠がまだ無い節の URL はそのまま。
- ゲストは、説明の「ゲスト: 名前」の行に書く。説明のほかの行はそのまま。ゲストがまだいない節の説明には触らない。
- 公式サイトのページから拾っているので、ページの作りが変わると拾えなくなる。そのときは何も書き換えず、ログに `league sync failed` が出る。

| 環境変数 | 内容 |
|---|---|
| `LEAGUE_SCHEDULE_URL` | 公式サイトの「日程・結果」のページ (既定 `https://ytama-league.com/schedule`)。空にすると写さない |
| `LEAGUE_SYNC_INTERVAL` | 取りにいく間隔 (既定 `30m`)。`0` で写さない |
