import { fetchAPI } from './api';

export interface News {
  id: number;
  title: string;
  /** 本文。改行が段落の区切り */
  body: string;
  /** 画像の URL。なければ null */
  image: string | null;
  /** 公開日時 */
  published_at: string;
}

/** 公開中のニュースを新しい順に返す。limit を渡すと、新しいほうからその件数だけ。 */
export function getNews(limit?: number): Promise<News[]> {
  return fetchAPI<News[]>(limit ? `/news?limit=${limit}` : '/news?limit=500');
}
