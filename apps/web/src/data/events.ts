import { fetchAPI } from './api';

export type EventKind = 'match' | 'stream' | 'event';

/** 予定。リーグ戦の日、配信、イベント */
export interface Event {
  id: number;
  kind: EventKind;
  title: string;
  description: string;
  starts_at: string;
  /** 終わる日時。決まっていなければ null */
  ends_at: string | null;
  /** 配信や告知の URL。なければ空 */
  url: string;
}

export const KIND_LABELS: Record<EventKind, string> = { match: 'リーグ戦', stream: '配信', event: 'イベント' };

/** まだ終わっていない予定を早い順に返す。kind を渡すと、その種類だけ。 */
export function getUpcomingEvents(kind?: EventKind): Promise<Event[]> {
  return fetchAPI<Event[]>(`/events?upcoming=true&limit=500${kind ? `&kind=${kind}` : ''}`);
}

/** その予定が終わる時刻。サイトは作った時点の内容なので、これを過ぎた予定は画面側(hide-past.ts)で隠す。 */
export function until(event: Event): string {
  return event.ends_at ?? event.starts_at;
}
