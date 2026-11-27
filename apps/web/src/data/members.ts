import { fetchAPI } from './api';

/** 「誕生日|6月7日」のような、見出しと内容の 1 行 */
export interface MemberDetail {
  label: string;
  value: string;
}

export type MemberLinkKind = 'youtube' | 'x' | 'raidori' | 'booth' | 'other';

export interface MemberLink {
  kind: MemberLinkKind;
  /** 表示名。kind が other のときに使う */
  label: string;
  url: string;
}

export interface MemberImage {
  id: number;
  /** 画像の URL */
  image: string;
}

export interface Member {
  /** URL に使う名前。/members/<slug>/ */
  slug: string;
  name: string;
  /** 二つ名(四字熟語) */
  title: string;
  /** 自己紹介。未入力なら空 */
  profile: string;
  /** メンバーカラー。カードや個別ページの差し色に使う。未入力なら空 */
  color: string;
  /** 立ち絵。並び順どおり。1 枚目を一覧のカードやトップに使う */
  images: MemberImage[];
  details: MemberDetail[];
  links: MemberLink[];
  /** 一覧での並び順 */
  sort_order: number;
  /** トップの整列での並び順(左から) */
  hero_order: number;
  /** トップの整列にだけ使う絵の URL。未登録なら null */
  hero_image: string | null;
}

/** メンバーを一覧の並び順で返す。 */
export function getMembers(): Promise<Member[]> {
  return fetchAPI<Member[]>('/members');
}

/** トップの整列の並び(左から)にする。 */
export function inHeroOrder(members: Member[]): Member[] {
  return [...members].sort((a, b) => a.hero_order - b.hero_order);
}

/** 一覧のカードやトップに使う立ち絵(1 枚目)の URL。立ち絵が無ければ undefined。 */
export function mainImage(member: Member): string | undefined {
  return member.images[0]?.image;
}

/** トップの整列に使う絵の URL。専用の絵が無ければ立ち絵の 1 枚目。どちらも無ければ undefined。 */
export function heroImage(member: Member): string | undefined {
  return member.hero_image ?? mainImage(member);
}

/** 差し色。メンバーカラーが未入力なら金色にする。 */
export function accentColor(member: Member): string {
  return member.color || '#c9a227';
}
