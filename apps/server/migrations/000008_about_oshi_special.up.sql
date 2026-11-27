-- いちばんの特典 (総数で決まるものなど)。回数ごとの特典とは別に、大きく出す
ALTER TABLE about ADD COLUMN oshi_special_title text NOT NULL DEFAULT '';
ALTER TABLE about ALTER COLUMN oshi_special_title DROP DEFAULT;
ALTER TABLE about ADD COLUMN oshi_special_description text NOT NULL DEFAULT '';
ALTER TABLE about ALTER COLUMN oshi_special_description DROP DEFAULT;

-- これまで「特典に添える文」に書いていた内容を、こちらへ移す
UPDATE about SET
    oshi_special_title = '珠恋狗ゆらおっぱいマウスパッド',
    oshi_special_description = '推しコメ総数1000件突破で、推しコメ回数の多い人から10名にプレゼント！',
    oshi_reward_note = ''
WHERE oshi_reward_note = '推しコメ総数1000件突破で、推しコメ回数の多い人から10名に、珠恋狗ゆらおっぱいマウスパッドをプレゼント！';
