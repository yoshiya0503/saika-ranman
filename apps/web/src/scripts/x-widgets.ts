// X の埋め込み(ポスト、タイムライン)を表示する。
// X のスクリプトは重いので、埋め込みが画面に近づいてから読み込む。
declare global {
  interface Window {
    twttr?: { widgets?: { load: (root?: Element) => void } };
  }
}

const WIDGETS_SRC = 'https://platform.twitter.com/widgets.js';
let requested = false;

function loadWidgets() {
  if (window.twttr?.widgets) {
    window.twttr.widgets.load();
    return;
  }
  if (requested) return;
  requested = true;

  const script = document.createElement('script');
  script.src = WIDGETS_SRC;
  script.async = true;
  document.head.append(script);
}

// ページを切り替えるたびに、新しいページの埋め込みを見張り直す。
document.addEventListener('astro:page-load', () => {
  const embeds = document.querySelectorAll('[data-x-embed]');
  if (embeds.length === 0) return;

  const observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        observer.disconnect();
        loadWidgets();
      }
    },
    { rootMargin: '600px' },
  );
  embeds.forEach((embed) => observer.observe(embed));
});

export {};
