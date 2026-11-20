// スタッフロールのように、ページを自動でゆっくり下へ流す。
//
// 手でスクロールできる普通のページのままにしておき、操作がない間だけ今の位置から流す。
// data-auto-scroll="<1 秒あたりのピクセル数>" を持つ要素があるページで動く。
const START_DELAY_MS = 600;
const RESUME_DELAY_MS = 2000;
// 自分で動かした位置とのずれがこれを超えたら、利用者がスクロールしたとみなす。
const USER_SCROLL_TOLERANCE_PX = 4;

let stopAutoScroll: (() => void) | undefined;

function start(speed: number) {
  let position = window.scrollY;
  let lastTime: number | undefined;
  let resumeAt = performance.now() + START_DELAY_MS;
  let frame = 0;

  const pause = () => {
    resumeAt = performance.now() + RESUME_DELAY_MS;
    lastTime = undefined;
  };

  const tick = (now: number) => {
    frame = requestAnimationFrame(tick);

    // スクロールバーのドラッグなど、イベントで拾えない操作もここで検知する。
    if (Math.abs(window.scrollY - position) > USER_SCROLL_TOLERANCE_PX) pause();
    if (now < resumeAt) {
      position = window.scrollY;
      return;
    }

    const bottom = document.documentElement.scrollHeight - window.innerHeight;
    if (position >= bottom) return;

    const elapsed = lastTime === undefined ? 0 : Math.min(now - lastTime, 100);
    lastTime = now;
    position = Math.min(position + (speed * elapsed) / 1000, bottom);
    window.scrollTo(0, position);
  };

  const events = ['wheel', 'touchstart', 'touchmove', 'keydown', 'pointerdown'] as const;
  events.forEach((type) => window.addEventListener(type, pause, { passive: true }));
  frame = requestAnimationFrame(tick);

  return () => {
    cancelAnimationFrame(frame);
    events.forEach((type) => window.removeEventListener(type, pause));
  };
}

document.addEventListener('astro:page-load', () => {
  stopAutoScroll?.();
  stopAutoScroll = undefined;

  const target = document.querySelector<HTMLElement>('[data-auto-scroll]');
  if (!target || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  stopAutoScroll = start(Number(target.dataset.autoScroll));
});

export {};
