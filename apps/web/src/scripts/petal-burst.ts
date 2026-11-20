// クリックした場所から花びらを散らす。
const PETAL_COUNT = 8;
const COLORS = ['#c8140f', '#990100', '#f4efe6', '#e6cf7a'];
// ロゴの花びらに合わせた、先が割れた桜の花びらの形
const PETAL_PATH = 'M10 24C3 17 1 9 5 2l5 4 5-4c4 7 2 15-5 22z';
const SVG_NS = 'http://www.w3.org/2000/svg';

const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const random = (min: number, max: number) => min + Math.random() * (max - min);

function createPetal(x: number, y: number) {
  const size = random(10, 18);
  const svg = document.createElementNS(SVG_NS, 'svg');
  svg.setAttribute('viewBox', '0 0 20 24');
  svg.setAttribute('aria-hidden', 'true');
  svg.style.cssText = `position:fixed;left:${x}px;top:${y}px;width:${size}px;height:${size * 1.2}px;pointer-events:none;z-index:9999;`;

  const path = document.createElementNS(SVG_NS, 'path');
  path.setAttribute('d', PETAL_PATH);
  path.setAttribute('fill', COLORS[Math.floor(Math.random() * COLORS.length)]);
  svg.append(path);
  return svg;
}

function burst(x: number, y: number) {
  for (let i = 0; i < PETAL_COUNT; i++) {
    const petal = createPetal(x, y);
    // ページを切り替えても消えないよう、body の外に置く。
    document.documentElement.append(petal);

    const angle = random(0, Math.PI * 2);
    const distance = random(30, 90);
    const dx = Math.cos(angle) * distance;
    // 散ったあと、少し下へ落ちる。
    const dy = Math.sin(angle) * distance + random(30, 70);
    const startTurn = random(0, 360);
    const endTurn = startTurn + random(-240, 240);

    petal
      .animate(
        [
          { transform: `translate(-50%, -50%) rotate(${startTurn}deg) scale(0.3)`, opacity: 1 },
          { opacity: 1, offset: 0.6 },
          { transform: `translate(calc(-50% + ${dx}px), calc(-50% + ${dy}px)) rotate(${endTurn}deg) scale(1)`, opacity: 0 },
        ],
        { duration: random(700, 1200), easing: 'cubic-bezier(0.2, 0.7, 0.3, 1)' },
      )
      .finished.finally(() => petal.remove());
  }
}

document.addEventListener('pointerdown', (event) => {
  if (reducedMotion.matches || event.button !== 0) return;
  burst(event.clientX, event.clientY);
});
