-- ニュース。published_at が NULL なら下書き、未来なら予約 (その時刻になるとサイトに出る)
CREATE TABLE news (
    id           bigserial PRIMARY KEY,
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL,
    title        text        NOT NULL,
    body         text        NOT NULL,
    image        text,
    published_at timestamptz
);
CREATE INDEX idx_news_published_at ON news (published_at);

-- 予定。kind は match (リーグ戦) / stream (配信) / event (イベント)
CREATE TABLE events (
    id          bigserial PRIMARY KEY,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    kind        text        NOT NULL,
    title       text        NOT NULL,
    description text        NOT NULL,
    starts_at   timestamptz NOT NULL,
    ends_at     timestamptz,
    url         text        NOT NULL
);
CREATE INDEX idx_events_starts_at ON events (starts_at);
