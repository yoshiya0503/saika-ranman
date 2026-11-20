// メンバーの情報は、サーバー(apps/server)の API から取る。編集は管理画面(/admin/)で行う。
// 開発中はページを開くたびに取り直すので、管理画面で保存して再読み込みすれば反映される。
// ビルドのときは、その時点の内容でページを作る。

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
}

// サーバーの場所。ビルドする環境に合わせて API_URL で変える
const API_URL = import.meta.env.API_URL ?? 'http://localhost:8090';

/** メンバーを一覧の並び順で返す。 */
export async function getMembers(): Promise<Member[]> {
  const url = `${API_URL}/api/v1/members`;
  let response: Response;
  try {
    response = await fetch(url);
  } catch (cause) {
    // 取れないまま進めると、メンバーのいないサイトができてしまうので止める
    throw new Error(`メンバーを取得できません。サーバー(apps/server)が動いているか確認してください: ${url}`, { cause });
  }
  if (!response.ok) {
    throw new Error(`メンバーを取得できません(${response.status}): ${url}`);
  }
  return response.json();
}

/** トップの整列の並び(左から)にする。 */
export function inHeroOrder(members: Member[]): Member[] {
  return [...members].sort((a, b) => a.hero_order - b.hero_order);
}

/** 一覧のカードやトップに使う立ち絵(1 枚目)の URL。立ち絵が無ければ undefined。 */
export function mainImage(member: Member): string | undefined {
  return member.images[0]?.image;
}

/** 差し色。メンバーカラーが未入力なら金色にする。 */
export function accentColor(member: Member): string {
  return member.color || '#c9a227';
}
