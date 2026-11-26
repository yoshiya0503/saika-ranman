// いま配信中のメンバーを、サイトのあちこちに出す。
// 配信の状態は分単位で変わるので、ページには埋め込まず、開いたときと、開いているあいだは 1 分おきにサーバーへ聞く。
//
//   [data-live="<slug>"]  そのメンバーが配信中のあいだだけ出すリンク(LiveLink.astro)。配信の URL を入れる
//   [data-live-any]       誰かが配信中のあいだだけ出すもの(ヘッダーの点など)
//   [data-live-list]      配信中の配信を並べる場所(トップ)。中の template が 1 本ぶんの型

interface LiveStream {
  video_id: string;
  title: string;
  member?: { slug: string; name: string; color: string };
}

const API_URL = '/api/v1/streams?status=live';
const REFRESH_MS = 60_000;

const watchURL = (stream: LiveStream) => `https://www.youtube.com/watch?v=${encodeURIComponent(stream.video_id)}`;

function show(streams: LiveStream[]) {
  const bySlug = new Map<string, LiveStream>();
  for (const stream of streams) {
    if (stream.member && !bySlug.has(stream.member.slug)) bySlug.set(stream.member.slug, stream);
  }

  document.querySelectorAll<HTMLAnchorElement>('[data-live]').forEach((link) => {
    const stream = bySlug.get(link.dataset.live ?? '');
    link.hidden = !stream;
    if (stream) {
      link.href = watchURL(stream);
      link.title = stream.title;
    }
  });

  document.querySelectorAll<HTMLElement>('[data-live-any]').forEach((el) => {
    el.hidden = streams.length === 0;
  });

  document.querySelectorAll<HTMLElement>('[data-live-list]').forEach((list) => {
    const template = list.querySelector<HTMLTemplateElement>('template')!;
    const items = streams.map((stream) => {
      const node = template.content.cloneNode(true) as DocumentFragment;
      const field = <T extends HTMLElement>(name: string) => node.querySelector<T>(`[data-field="${name}"]`)!;
      field<HTMLAnchorElement>('link').href = watchURL(stream);
      field('link').style.setProperty('--member', stream.member?.color || '#c9a227');
      field('member').textContent = stream.member?.name ?? '';
      field('title').textContent = stream.title;
      return node;
    });
    list.querySelector('[data-slot="items"]')!.replaceChildren(...items);
    list.hidden = streams.length === 0;
  });
}

async function refresh() {
  try {
    const response = await fetch(API_URL);
    if (!response.ok) throw new Error(`${API_URL} returned ${response.status}`);
    show(await response.json());
  } catch (error) {
    // 取れなくても、サイトの表示は止めない(配信中の表示が出ないだけ)
    console.error(error);
  }
}

// 画面の切り替え(ClientRouter)のたびに、新しいページへ出し直す
document.addEventListener('astro:page-load', refresh);
window.setInterval(() => {
  if (document.visibilityState === 'visible') refresh();
}, REFRESH_MS);

export {};
