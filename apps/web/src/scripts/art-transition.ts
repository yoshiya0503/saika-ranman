// メンバーの立ち絵を、クリックした場所から個別ページへ拡大しながら移す。
//
// 立ち絵は同じページに複数回出る(トップの整列とカード)ので、名前を固定で付けると重複する。
// クリックされた 1 枚にだけ view-transition-name を付ける。
import type { TransitionBeforePreparationEvent, TransitionBeforeSwapEvent } from 'astro:transitions/client';

const IMAGE_WAIT_MS = 1500;

const artName = (slug: string) => `art-${slug}`;

function nameOnly(root: Document, target: HTMLElement | null | undefined) {
  root.querySelectorAll<HTMLElement>('[data-art]').forEach((el) => {
    el.style.viewTransitionName = '';
  });
  if (target?.dataset.art) {
    target.style.viewTransitionName = artName(target.dataset.art);
  }
}

// 遷移先の立ち絵を読み込み終えてから切り替える。
// 待たないと、初回は空の枠へ拡大したあとで絵が遅れて出る。
async function preloadDetailArt(doc: Document) {
  const img = doc.querySelector<HTMLImageElement>('[data-art-detail] img');
  if (!img) return;

  const preload = new Image();
  preload.sizes = img.sizes;
  preload.srcset = img.srcset;
  preload.src = img.src;

  await Promise.race([
    preload.decode().catch(() => undefined),
    new Promise((resolve) => setTimeout(resolve, IMAGE_WAIT_MS)),
  ]);
}

document.addEventListener('astro:before-preparation', (event: TransitionBeforePreparationEvent) => {
  const link = event.sourceElement?.closest('a');
  nameOnly(document, link?.querySelector<HTMLElement>('[data-art]'));

  const load = event.loader;
  event.loader = async () => {
    await load();
    await preloadDetailArt(event.newDocument);
  };
});

// 個別ページから戻るときは、戻り先にある同じメンバーの立ち絵へ縮める。
document.addEventListener('astro:before-swap', (event: TransitionBeforeSwapEvent) => {
  const slug = event.from.pathname.match(/^\/members\/([^/]+)\/$/)?.[1];
  if (!slug) return;
  nameOnly(event.newDocument, event.newDocument.querySelector<HTMLElement>(`[data-art="${CSS.escape(slug)}"]`));
});
