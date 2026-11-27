export const SITE_NAME = '彩華爛漫';
export const SITE_DESCRIPTION = '「彩華爛漫」の公式サイト';

export const NAV_ITEMS = [
  { href: '/', label: 'ホーム', en: 'HOME' },
  { href: '/about/', label: 'チーム紹介', en: 'ABOUT' },
  { href: '/news/', label: 'ニュース', en: 'NEWS' },
  { href: '/members/', label: 'メンバー', en: 'MEMBER' },
  { href: '/events/', label: 'イベント', en: 'EVENT' },
  { href: '/streams/', label: '配信ポータル', en: 'STREAMS' },
  { href: '/schedule/', label: 'スケジュール', en: 'SCHEDULE' },
  { href: '/oshi-thanks/', label: '推しコメ', en: 'THANKS' },
] as const;

export const X_HANDLE = '_SaikaRanman_';
export const X_URL = `https://x.com/${X_HANDLE}`;

/** フッターに並べる、決まりごとや連絡先のページ */
export const FOOTER_ITEMS = [
  { href: '/about/', label: 'チーム紹介' },
  { href: '/guidelines/', label: 'ファンアートの決まりごと' },
  { href: '/about/#contact', label: 'お問い合わせ' },
  { href: '/privacy/', label: 'プライバシーポリシー' },
] as const;

/** 参加しているリーグ */
export const LEAGUE_NAME = 'わいたまりーぐ';
export const LEAGUE_URL = 'https://ytama-league.com/';
/** リーグの公式配信のチャットに書くと、チームへの 1 票になる言葉 */
export const OSHI_KEYWORD = '彩華推し';
