// サイトのページは作った時点の内容なので、時間がたつと「これからの予定」に終わった予定が残る。
// data-until(その予定が終わる時刻)を過ぎたものを、開いた時点で隠す。
//
//   <ul data-upcoming>            予定の並び
//     <li data-until="...">       1 件。時刻を過ぎていれば隠す
//   <p data-upcoming-empty hidden>  全部隠れたときに出す文言(data-upcoming の直後に置く)
//
// data-upcoming-limit="1" を付けると、残ったうち先頭のその件数だけを出す(「次の配信」用)。

function hidePast() {
  const now = Date.now();
  document.querySelectorAll<HTMLElement>('[data-upcoming]').forEach((list) => {
    const limit = Number(list.dataset.upcomingLimit) || Infinity;
    let shown = 0;
    list.querySelectorAll<HTMLElement>('[data-until]').forEach((item) => {
      const over = new Date(item.dataset.until ?? '').getTime() < now;
      item.hidden = over || shown >= limit;
      if (!item.hidden) shown++;
    });
    const empty = list.nextElementSibling;
    if (empty instanceof HTMLElement && empty.hasAttribute('data-upcoming-empty')) {
      empty.hidden = shown > 0;
    }
  });
}

// 画面の切り替え(ClientRouter)のたびに、新しいページに対して行う
document.addEventListener('astro:page-load', hidePast);

export {};
