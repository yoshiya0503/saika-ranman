// 推しコメのまとめをサーバーから受け取り、推しコメ Thanks のページに並べる。
// 受け取る形は apps/server/pkg/services の OshiSummary と同じ。
interface OshiSummary {
  season: number;
  /** 新しい節が先 */
  rounds: { round: number; names: string[] }[];
  /** 推しコメした節が多い順の上位 */
  top: { name: string; count: number }[];
}

const API_URL = '/api/v1/oshi/thanks';

function fill(template: HTMLTemplateElement, values: Record<string, string>) {
  const node = template.content.cloneNode(true) as DocumentFragment;
  for (const [key, value] of Object.entries(values)) {
    const target = node.querySelector(`[data-field="${key}"]`);
    if (target) target.textContent = value;
  }
  return node;
}

function render(root: HTMLElement, summary: OshiSummary) {
  const template = (name: string) => root.querySelector<HTMLTemplateElement>(`template[data-template="${name}"]`)!;
  const slot = (name: string) => root.querySelector<HTMLElement>(`[data-slot="${name}"]`)!;

  if (summary.rounds.length === 0) {
    slot('empty').hidden = false;
    return;
  }

  slot('top-list').append(
    ...summary.top.map((s) => fill(template('supporter'), { name: s.name, count: `${s.count}節` })),
  );
  slot('top').hidden = summary.top.length === 0;

  for (const round of summary.rounds) {
    const section = fill(template('round'), { title: `第${round.round}節` });
    section
      .querySelector('[data-slot="names"]')!
      .append(...round.names.map((name) => fill(template('name'), { name })));
    slot('rounds').append(section);
  }
}

document.addEventListener('astro:page-load', async () => {
  const root = document.querySelector<HTMLElement>('[data-oshi-thanks]');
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
