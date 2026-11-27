-- 推しコメの特典。rewards は「3回|オリジナルスマホ壁紙」のような、回数と内容の並び
ALTER TABLE about ADD COLUMN oshi_rewards jsonb NOT NULL DEFAULT '[]';
ALTER TABLE about ALTER COLUMN oshi_rewards DROP DEFAULT;
ALTER TABLE about ADD COLUMN oshi_reward_note text NOT NULL DEFAULT '';
ALTER TABLE about ALTER COLUMN oshi_reward_note DROP DEFAULT;

UPDATE about SET
    oshi_rewards = '[
        {"label": "3回", "value": "オリジナルスマホ壁紙"},
        {"label": "9回", "value": "サイン入りデジタル色紙"},
        {"label": "15回", "value": "好きなメンバーの直筆アイコン"},
        {"label": "18回", "value": "好きなメンバー3名とVC繋いで四麻友人戦"}
    ]',
    oshi_reward_note = '推しコメ総数1000件突破で、推しコメ回数の多い人から10名に、珠恋狗ゆらおっぱいマウスパッドをプレゼント！';
