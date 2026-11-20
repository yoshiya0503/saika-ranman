-- メンバーの YouTube の配信と動画。YouTube から定期的に取って写したもの (管理画面からは書かない)。
-- status は live (配信中) / upcoming (配信予定) / archive (終わった配信、動画)
CREATE TABLE streams (
    id            bigserial PRIMARY KEY,
    created_at    timestamptz NOT NULL,
    updated_at    timestamptz NOT NULL,
    member_id     bigint      NOT NULL,
    video_id      text        NOT NULL,
    title         text        NOT NULL,
    thumbnail_url text        NOT NULL,
    status        text        NOT NULL,
    scheduled_at  timestamptz,
    started_at    timestamptz,
    ended_at      timestamptz,
    published_at  timestamptz NOT NULL,
    CONSTRAINT fk_streams_member FOREIGN KEY (member_id) REFERENCES members (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_streams_video_id ON streams (video_id);
CREATE INDEX idx_streams_member_id ON streams (member_id);
