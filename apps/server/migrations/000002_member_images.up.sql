-- メンバーの立ち絵を複数持てるようにする。sort_order の小さい順に並べ、1 枚目を一覧のカードやトップに使う
CREATE TABLE member_images (
    id         bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    member_id  bigint      NOT NULL,
    image      text        NOT NULL,
    sort_order bigint      NOT NULL,
    CONSTRAINT fk_members_images FOREIGN KEY (member_id) REFERENCES members (id) ON DELETE CASCADE
);
CREATE INDEX idx_member_images_member_id ON member_images (member_id);

-- これまでの 1 枚を、1 枚目として引き継ぐ
INSERT INTO member_images (created_at, updated_at, member_id, image, sort_order)
SELECT now(), now(), id, image, 1 FROM members WHERE image IS NOT NULL;

ALTER TABLE members DROP COLUMN image;
