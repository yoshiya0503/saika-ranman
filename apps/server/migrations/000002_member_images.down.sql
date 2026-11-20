ALTER TABLE members ADD COLUMN image text;

-- 1 枚目だけを戻す (2 枚目以降は失われる)
UPDATE members SET image = first.image
FROM (
    SELECT DISTINCT ON (member_id) member_id, image FROM member_images ORDER BY member_id, sort_order, id
) AS first
WHERE first.member_id = members.id;

DROP TABLE member_images;
