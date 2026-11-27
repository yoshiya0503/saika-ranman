-- チーム紹介の文章。行は 1 つだけで、管理画面から書き換える
CREATE TABLE about (
    id                 bigserial PRIMARY KEY,
    created_at         timestamptz NOT NULL,
    updated_at         timestamptz NOT NULL,
    summary            text        NOT NULL,
    description        text        NOT NULL,
    league_name        text        NOT NULL,
    league_url         text        NOT NULL,
    league_description text        NOT NULL,
    oshi_description   text        NOT NULL
);

INSERT INTO about (created_at, updated_at, summary, description, league_name, league_url, league_description, oshi_description)
VALUES (
    now(), now(),
    '彩華爛漫(さいからんまん)は、配信者の麻雀リーグ「わいたまりーぐ」に参加しているチームです。歌劇団をイメージした5人で、毎週日曜21時の対局に臨みます。',
    '彩華爛漫(さいからんまん)は、配信者の麻雀リーグ「わいたまりーぐ」に、第7シーズンから参加しているチームです。歌劇団をイメージした5人で、卓の上の一局一局を舞台に、毎週の対局に臨みます。',
    'わいたまりーぐ',
    'https://ytama-league.com/',
    E'配信者どうしがチームを組んで戦う、麻雀のリーグ戦です。第7シーズンは12チームが参加し、2026年11月29日から2027年4月11日まで、全18節を戦います。\n\n対局は毎週日曜の21時から。リーグの公式配信のほか、メンバーそれぞれの視点の配信でも応援できます。',
    E'わいたまりーぐには、見ている人がチームを応援できる「推しコメント」という仕組みがあります。リーグの公式配信のチャットに、応援したいチームの合言葉を書くと、そのチームに1票が入ります。\n\n・書く場所は、リーグの公式配信のチャットです(メンバー個人の配信のチャットは数えられません)。\n・1回の配信につき、1人1票です。同じ配信で何度書いても1票になります。\n・シーズンを通した票の平均が多かった上位3チームが、「最推しチーム賞」として表彰されます。'
);
