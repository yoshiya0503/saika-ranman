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
  /** 特典の下に添える文 */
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
