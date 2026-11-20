-- 名前の付け方 (idx_<表>_<列>、fk_<表>_<関連>) と型は GORM のモデルに合わせている。
-- ずれると pkg/database の TestSchemaMatchesModels が落ちる。
-- 時刻 (created_at / updated_at) と既定値はアプリが入れるので、DEFAULT は持たない。

-- メンバー。details は [{label, value}]、links は [{kind, label, url}]
CREATE TABLE members (
    id         bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    slug       text        NOT NULL,
    name       text        NOT NULL,
    title      text        NOT NULL,
    profile    text        NOT NULL,
    color      text        NOT NULL,
    image      text,
    details    jsonb       NOT NULL,
    links      jsonb       NOT NULL,
    sort_order bigint      NOT NULL,
    hero_order bigint      NOT NULL
);
CREATE UNIQUE INDEX idx_members_slug ON members (slug);

-- 管理画面に入れる人。Discord のアカウントで見分ける
CREATE TABLE admins (
    id         bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    discord_id text        NOT NULL,
    name       text        NOT NULL,
    avatar_url text        NOT NULL,
    role       text        NOT NULL,
    status     text        NOT NULL,
    login_at   timestamptz
);
CREATE UNIQUE INDEX idx_admins_discord_id ON admins (discord_id);

-- 管理画面のログイン状態。token_hash は Cookie に入れたトークンの SHA-256
CREATE TABLE admin_sessions (
    id         bigserial PRIMARY KEY,
    token_hash text        NOT NULL,
    admin_id   bigint      NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT fk_admin_sessions_admin FOREIGN KEY (admin_id) REFERENCES admins (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_admin_sessions_token_hash ON admin_sessions (token_hash);

-- 推しコメ: リーグの参加チーム
CREATE TABLE teams (
    id         bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    slug       text        NOT NULL,
    name       text        NOT NULL,
    phrase     text        NOT NULL,
    is_own     boolean     NOT NULL
);
CREATE UNIQUE INDEX idx_teams_slug ON teams (slug);

-- 推しコメ: リーグ戦の節
CREATE TABLE rounds (
    id         bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    season     bigint      NOT NULL,
    number     bigint      NOT NULL,
    stream_url text        NOT NULL
);
CREATE UNIQUE INDEX idx_rounds_season_number ON rounds (season, number);

-- 推しコメ: 有効になった推しコメ。1 つの節につき 1 人 1 件
CREATE TABLE oshi_comments (
    id                bigserial PRIMARY KEY,
    created_at        timestamptz NOT NULL,
    updated_at        timestamptz NOT NULL,
    round_id          bigint      NOT NULL,
    team_id           bigint      NOT NULL,
    author_channel_id text        NOT NULL,
    author_name       text        NOT NULL,
    commented_at      timestamptz NOT NULL,
    CONSTRAINT fk_oshi_comments_round FOREIGN KEY (round_id) REFERENCES rounds (id),
    CONSTRAINT fk_oshi_comments_team FOREIGN KEY (team_id) REFERENCES teams (id)
);
CREATE UNIQUE INDEX idx_oshi_comments_round_author ON oshi_comments (round_id, author_channel_id);
CREATE INDEX idx_oshi_comments_team_id ON oshi_comments (team_id);
