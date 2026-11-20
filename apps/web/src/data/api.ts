// サーバー(apps/server)の API から取る。編集は管理画面(/admin/)で行う。
// 開発中はページを開くたびに取り直すので、管理画面で保存して再読み込みすれば反映される。
// ビルドのときは、その時点の内容でページを作る。

// サーバーの場所。ビルドする環境に合わせて API_URL で変える
const API_URL = import.meta.env.API_URL ?? 'http://localhost:8090';

// ビルドのときは、同じ path を何ページぶんも取りにいかないよう、1 回取った結果を使い回す。
// 開発中は使い回さない(管理画面で保存した内容が、再読み込みですぐ出るように)。
const built = new Map<string, Promise<unknown>>();

/** /api/v1 以下の path を取って JSON で返す。取れなければビルドを止める。 */
export function fetchAPI<T>(path: string): Promise<T> {
  if (import.meta.env.DEV) return request<T>(path);
  if (!built.has(path)) built.set(path, request<T>(path));
  return built.get(path) as Promise<T>;
}

async function request<T>(path: string): Promise<T> {
  const url = `${API_URL}/api/v1${path}`;
  let response: Response;
  try {
    response = await fetch(url);
  } catch (cause) {
    // 取れないまま進めると、中身のないサイトができてしまうので止める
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
