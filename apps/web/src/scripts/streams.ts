// 配信ポータル(pages/streams.astro)に、サーバーから受け取った配信と動画を並べる。
// サーバーは、メンバーの YouTube から数分おきに取った内容を、配信中 → 配信予定(近い順)→ 終わったもの(新しい順)で返す。

interface Stream {
  video_id: string;
  title: string;
  thumbnail_url: string;
  status: 'live' | 'upcoming' | 'archive';
  scheduled_at: string | null;
  started_at: string | null;
  published_at: string;
  member?: { name: string; color: string };
}

const API_URL = '/api/v1/streams?limit=200';
// 終わった配信と動画は、新しいほうからこの本数だけ出す
const ARCHIVE_COUNT = 12;

const dayTime = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', month: 'numeric', day: 'numeric', weekday: 'short', hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', month: 'numeric', day: 'numeric', weekday: 'short' });

function timeText(stream: Stream): string {
  if (stream.status === 'live') return '配信中';
  if (stream.status === 'upcoming') return stream.scheduled_at ? `${dayTime.format(new Date(stream.scheduled_at))} 開始` : '配信予定';
  return day.format(new Date(stream.started_at ?? stream.published_at));
}

function card(template: HTMLTemplateElement, stream: Stream): DocumentFragment {
  const node = template.content.cloneNode(true) as DocumentFragment;
  const field = <T extends HTMLElement>(name: string) => node.querySelector<T>(`[data-field="${name}"]`)!;

  field<HTMLAnchorElement>('link').href = `https://www.youtube.com/watch?v=${encodeURIComponent(stream.video_id)}`;
  field<HTMLImageElement>('thumbnail').src = stream.thumbnail_url;
  field('live').hidden = stream.status !== 'live';
  field('color').style.backgroundColor = stream.member?.color || '#c9a227';
  field('member').textContent = stream.member?.name ?? '';
  field('time').textContent = timeText(stream);
  field('title').textContent = stream.title;
  return node;
}

function render(root: HTMLElement, streams: Stream[]) {
  const template = root.querySelector<HTMLTemplateElement>('template[data-template="stream"]')!;
  let shown = 0;
  root.querySelectorAll<HTMLElement>('[data-section]').forEach((section) => {
    const status = section.dataset.section;
    let items = streams.filter((stream) => stream.status === status);
    if (status === 'archive') items = items.slice(0, ARCHIVE_COUNT);
    section.querySelector('[data-slot="list"]')!.replaceChildren(...items.map((stream) => card(template, stream)));
    section.hidden = items.length === 0;
    shown += items.length;
  });
  root.querySelector<HTMLElement>('[data-slot="empty"]')!.hidden = shown > 0;
}

document.addEventListener('astro:page-load', async () => {
  const root = document.querySelector<HTMLElement>('[data-streams]');
  if (!root) return;

  try {
    const response = await fetch(API_URL);
    if (!response.ok) throw new Error(`${API_URL} returned ${response.status}`);
    render(root, await response.json());
  } catch (error) {
    console.error(error);
    root.querySelector<HTMLElement>('[data-slot="empty"]')!.hidden = false;
  }
});

export {};
