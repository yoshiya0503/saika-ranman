// サーバー(apps/server)の API から取る。編集は管理画面(/admin/)で行う。
// ページを開くたびに取り直すので、管理画面で保存した内容がそのまま出る。

// サーバーの場所。動かす環境に合わせて、環境変数 API_URL で変える
const API_URL = process.env.API_URL ?? 'http://localhost:8090';

/** /api/v1 以下の path を取って JSON で返す。取れなければエラーにする(中身の欠けたページを出さない)。 */
export async function fetchAPI<T>(path: string): Promise<T> {
  const url = `${API_URL}/api/v1${path}`;
  let response: Response;
  try {
    response = await fetch(url);
  } catch (cause) {
    throw new Error(`サーバーから取得できません。サーバー(apps/server)が動いているか確認してください: ${url}`, { cause });
  }
  if (!response.ok) {
    throw new Error(`サーバーから取得できません(${response.status}): ${url}`);
  }
  return response.json();
}

const dateFormat = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', year: 'numeric', month: '2-digit', day: '2-digit' });
const dayFormat = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', month: 'numeric', day: 'numeric', weekday: 'short' });
const timeFormat = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', hour: '2-digit', minute: '2-digit' });

/** 2027.01.10(日本時間) */
export function formatDate(iso: string): string {
  return dateFormat.format(new Date(iso)).replaceAll('/', '.');
}

/** 1/10(日)(日本時間) */
export function formatDay(iso: string): string {
  return dayFormat.format(new Date(iso));
}

/** 20:00(日本時間) */
export function formatTime(iso: string): string {
  return timeFormat.format(new Date(iso));
}
