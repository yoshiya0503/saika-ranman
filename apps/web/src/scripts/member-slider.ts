// メンバーの立ち絵のスライダー(MemberSlider.astro)に、矢印・点・自動送りを足す。
// スライドの移動はブラウザの横スクロール(scroll-snap)なので、スワイプやトラックパッドでもそのまま動く。

// 何も操作しなければ、この間隔で次の 1 枚へ送る
const AUTO_ADVANCE_MS = 5000;

function setup(slider: HTMLElement) {
  const track = slider.querySelector<HTMLElement>('[data-slider-track]');
  const slides = slider.querySelectorAll<HTMLElement>('[data-slide]');
  const dots = slider.querySelectorAll<HTMLElement>('[data-slider-dot]');
  if (!track || slides.length < 2) return;

  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const current = () => Math.round(track.scrollLeft / track.clientWidth);
  const show = (index: number) => {
    // 端まで行ったら反対の端へ回る
    const target = (index + slides.length) % slides.length;
    track.scrollTo({ left: target * track.clientWidth, behavior: reduceMotion ? 'auto' : 'smooth' });
  };

  track.addEventListener('scroll', () => {
    const index = current();
    dots.forEach((dot, i) => (i === index ? dot.setAttribute('aria-current', 'true') : dot.removeAttribute('aria-current')));
  });

  // 見る人が一度でも触ったら、勝手に送るのはやめる
  let timer: number | undefined;
  const stopAutoAdvance = () => window.clearInterval(timer);
  if (!reduceMotion) {
    timer = window.setInterval(() => show(current() + 1), AUTO_ADVANCE_MS);
  }
  for (const type of ['pointerdown', 'wheel', 'keydown', 'touchstart'] as const) {
    slider.addEventListener(type, stopAutoAdvance, { passive: true });
  }
  // ページを移ったら、古いページのタイマーを残さない
  document.addEventListener('astro:before-swap', stopAutoAdvance, { once: true });

  slider.querySelector('[data-slider-prev]')?.addEventListener('click', () => show(current() - 1));
  slider.querySelector('[data-slider-next]')?.addEventListener('click', () => show(current() + 1));
  dots.forEach((dot, index) => dot.addEventListener('click', () => show(index)));
  track.addEventListener('keydown', (event) => {
    if (event.key === 'ArrowLeft') show(current() - 1);
    if (event.key === 'ArrowRight') show(current() + 1);
  });
}

// 画面の切り替え(ClientRouter)のたびに、新しいページのスライダーを用意する
document.addEventListener('astro:page-load', () => {
  document.querySelectorAll<HTMLElement>('[data-slider]:not([data-slider-ready])').forEach((slider) => {
    slider.dataset.sliderReady = '';
    setup(slider);
  });
});

export {};
