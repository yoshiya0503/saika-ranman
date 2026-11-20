-- 推しコメ: リーグの参加チーム
CREATE TABLE teams (
    id         bigserial PRIMARY KEY,
    slug       text        NOT NULL UNIQUE,
    name       text        NOT NULL,
    phrase     text        NOT NULL,
    is_own     boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- 推しコメ: リーグ戦の節
CREATE TABLE rounds (
    id         bigserial PRIMARY KEY,
    season     integer     NOT NULL,
    number     integer     NOT NULL,
    stream_url text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (season, number)
);

-- 推しコメ: 有効になった推しコメ。1 つの節につき 1 人 1 件
CREATE TABLE oshi_comments (
    id                bigserial PRIMARY KEY,
    round_id          bigint      NOT NULL REFERENCES rounds (id),
    team_id           bigint      NOT NULL REFERENCES teams (id),
    author_channel_id text        NOT NULL,
    author_name       text        NOT NULL,
    commented_at      timestamptz NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (round_id, author_channel_id)
);
CREATE INDEX idx_oshi_comments_team_id ON oshi_comments (team_id);

-- メンバー。details は [{label, value}]、links は [{kind, label, url}]
CREATE TABLE members (
    id         bigserial PRIMARY KEY,
    slug       text        NOT NULL UNIQUE,
    name       text        NOT NULL,
    title      text        NOT NULL DEFAULT '',
    profile    text        NOT NULL DEFAULT '',
    color      text        NOT NULL DEFAULT '',
    image_url  text        NOT NULL DEFAULT '',
    details    jsonb       NOT NULL DEFAULT '[]',
    links      jsonb       NOT NULL DEFAULT '[]',
    sort_order integer     NOT NULL DEFAULT 0,
    hero_order integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- 管理画面に入れる人。Discord のアカウントで見分ける
CREATE TABLE admin_users (
    id         bigserial PRIMARY KEY,
    discord_id text        NOT NULL UNIQUE,
    name       text        NOT NULL,
    avatar_url text        NOT NULL DEFAULT '',
    role       text        NOT NULL DEFAULT 'editor',
    status     text        NOT NULL DEFAULT 'pending',
    login_at   timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- 管理画面のログイン状態。token_hash は Cookie に入れたトークンの SHA-256
CREATE TABLE admin_sessions (
    id            bigserial PRIMARY KEY,
    token_hash    text        NOT NULL UNIQUE,
    admin_user_id bigint      NOT NULL REFERENCES admin_users (id) ON DELETE CASCADE,
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
