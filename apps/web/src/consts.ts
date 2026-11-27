export const SITE_NAME = '彩華爛漫';
export const SITE_DESCRIPTION = '「彩華爛漫」の公式サイト';

/** メンバーの一覧(トップのメンバーの段) */
export const MEMBERS_URL = '/#members';

export const NAV_ITEMS: { href: string; label: string; en: string; match?: string }[] = [
  { href: '/', label: 'ホーム', en: 'HOME' },
  { href: '/about/', label: 'チーム紹介', en: 'ABOUT' },
  { href: '/news/', label: 'ニュース', en: 'NEWS' },
  // メンバーの一覧はトップにあるので、別のページにせず、トップのその場所へ送る。match は、個別ページにいるときに印を付けるため
  { href: MEMBERS_URL, label: 'メンバー', en: 'MEMBER', match: '/members/' },
  { href: '/events/', label: 'イベント', en: 'EVENT' },
  { href: '/streams/', label: '配信ポータル', en: 'STREAMS' },
  { href: '/schedule/', label: 'スケジュール', en: 'SCHEDULE' },
  { href: '/oshi-thanks/', label: '推しコメ', en: 'THANKS' },
];

export const X_HANDLE = '_SaikaRanman_';
export const X_URL = `https://x.com/${X_HANDLE}`;

/** フッターに並べる、決まりごとや連絡先のページ */
export const FOOTER_ITEMS = [
  { href: '/about/', label: 'チーム紹介' },
  { href: '/guidelines/', label: 'ファンアートの決まりごと' },
  { href: '/contact/', label: 'お問い合わせ' },
  { href: '/privacy/', label: 'プライバシーポリシー' },
] as const;
