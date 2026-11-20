// クリックした場所から花びらを散らす。
// メンバーのイメージカラー(赤、青、緑、ピンク、黄)。1 回のクリックで各色 2 枚ずつ散る。
const COLORS = ['#e0453a', '#3b8fe0', '#3fbf7f', '#f29bb5', '#f2c94c'];
const PETAL_COUNT = COLORS.length * 2;
// ロゴの花びらに合わせた、先が割れた桜の花びらの形
const PETAL_PATH = 'M10 24C3 17 1 9 5 2l5 4 5-4c4 7 2 15-5 22z';
const SVG_NS = 'http://www.w3.org/2000/svg';

const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const random = (min: number, max: number) => min + Math.random() * (max - min);

function createPetal(x: number, y: number, color: string) {
  const size = random(9, 15);
  const svg = document.createElementNS(SVG_NS, 'svg');
  svg.setAttribute('viewBox', '0 0 20 24');
  svg.setAttribute('aria-hidden', 'true');
  svg.style.cssText = `position:fixed;left:${x}px;top:${y}px;width:${size}px;height:${size * 1.2}px;pointer-events:none;z-index:9999;`;

  const path = document.createElementNS(SVG_NS, 'path');
  path.setAttribute('d', PETAL_PATH);
  path.setAttribute('fill', color);
  svg.append(path);
  return svg;
}

function burst(x: number, y: number) {
  for (let i = 0; i < PETAL_COUNT; i++) {
    const petal = createPetal(x, y, COLORS[i % COLORS.length]);
    // ページを切り替えても消えないよう、body の外に置く。
    document.documentElement.append(petal);

    const angle = random(0, Math.PI * 2);
    const distance = random(16, 48);
    const dx = Math.cos(angle) * distance;
    // 散ったあと、少し下へ落ちる。
    const dy = Math.sin(angle) * distance + random(14, 34);
    const startTurn = random(0, 360);
    const endTurn = startTurn + random(-240, 240);

    petal
      .animate(
        [
          { transform: `translate(-50%, -50%) rotate(${startTurn}deg) scale(0.3)`, opacity: 1 },
          { opacity: 1, offset: 0.6 },
          { transform: `translate(calc(-50% + ${dx}px), calc(-50% + ${dy}px)) rotate(${endTurn}deg) scale(1)`, opacity: 0 },
        ],
        { duration: random(600, 1000), easing: 'cubic-bezier(0.2, 0.7, 0.3, 1)' },
      )
      .finished.finally(() => petal.remove());
  }
}

document.addEventListener('pointerdown', (event) => {
  if (reducedMotion.matches || event.button !== 0) return;
  burst(event.clientX, event.clientY);
});
