import { fetchAPI } from './api';

/** チーム紹介の文章。管理画面の「チーム紹介」で書き換える。文章は、空行が段落の区切り。 */
export interface About {
  /** トップに出す短い紹介 */
  summary: string;
  /** チーム紹介のページの「彩華爛漫とは」 */
  description: string;
  league_name: string;
  league_url: string;
  league_description: string;
  /** 「推しコメとは」 */
  oshi_description: string;
  /** 推しコメの特典。回数(label)と内容(value) */
  oshi_rewards: { label: string; value: string }[];
  /** いちばんの特典(総数で決まるものなど)。大きく出す。名前が空なら出さない */
  oshi_special_title: string;
  oshi_special_description: string;
  /** 特典の下に添える文(受け取り方など) */
  oshi_reward_note: string;
  /** 応援の合言葉(リーグの公式配信のチャットに書くと 1 票になる言葉)。チームが未登録なら空 */
  oshi_phrase: string;
}

export function getAbout(): Promise<About> {
  return fetchAPI<About>('/about');
}

/** 文章を、空行で段落に分ける。 */
export function paragraphs(text: string): string[] {
  return text.split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean);
}

/**
 * 文章を、ふつうの文と URL に分ける。URL のうしろに続けて書いた句読点やかっこは、URL に含めない。
 */
export function linkParts(text: string): { text: string; url?: string }[] {
  const parts: { text: string; url?: string }[] = [];
  let last = 0;
  for (const match of text.matchAll(/https?:\/\/[\w\-.~:/?#[\]@!$&'()*+,;=%]+/g)) {
    const url = match[0].replace(/[.,;:!?)\]']+$/, '');
    if (match.index > last) parts.push({ text: text.slice(last, match.index) });
    parts.push({ text: url, url });
    last = match.index + url.length;
  }
  if (last < text.length) parts.push({ text: text.slice(last) });
  return parts;
}

/** 特典が 1 つでもあるか(無ければ、特典の段ごと出さない)。 */
export function hasRewards(about: About): boolean {
  return about.oshi_rewards.length > 0 || about.oshi_special_title !== '';
}
