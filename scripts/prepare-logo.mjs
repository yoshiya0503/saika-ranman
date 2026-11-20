// ロゴ画像から、サイトで使う派生ファイルを作る。
// 使い方: node scripts/prepare-logo.mjs <ロゴ画像>
//   apps/web/src/assets/logo.webp     ヘッダー用
//   apps/web/public/favicon.png       ファビコン
//   apps/web/public/cursors/*.png     マウスカーソル(通常とリンク上、それぞれ等倍と 2 倍)
import { mkdir } from 'node:fs/promises';
import sharp from 'sharp';

const [input] = process.argv.slice(2);
if (!input) {
  console.error('usage: node scripts/prepare-logo.mjs <logo>');
  process.exit(1);
}

const web = 'apps/web';
const transparent = { r: 0, g: 0, b: 0, alpha: 0 };
const square = (size) => sharp(input).trim().resize(size, size, { fit: 'contain', background: transparent });

await mkdir(`${web}/public/cursors`, { recursive: true });
await square(512).webp({ quality: 90 }).toFile(`${web}/src/assets/logo.webp`);
await square(180).png().toFile(`${web}/public/favicon.png`);

// カーソルは 32x32。左上に矢印、右下に小さなロゴを置く。クリック位置は矢印の先端(1, 1)。
const LOGO_SIZE = 21;
const LOGO_OFFSET = 32 - LOGO_SIZE;

const svg = (size, body) =>
  Buffer.from(`<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 32 32">${body}</svg>`);

const arrow = (size, fill) =>
  svg(
    size,
    `<path d="M1.5 1.500v15l4-3.600 2.900 6.300 2.700-1.300-2.900-6.200h5.300z" fill="${fill}" stroke="#161616" stroke-width="1.200" stroke-linejoin="round"/>`,
  );

// リンクの上では、ロゴの外側にゴールドのひし形の縁を付け、矢印もゴールドにする。
const goldDiamond = (size) => {
  const c = LOGO_OFFSET + LOGO_SIZE / 2;
  const r = LOGO_SIZE / 2 + 0.5;
  return svg(size, `<path d="M${c} ${c - r} ${c + r} ${c} ${c} ${c + r} ${c - r} ${c}Z" fill="#e6cf7a"/>`);
};

for (const scale of [1, 2]) {
  const size = 32 * scale;
  const suffix = scale === 1 ? '' : '@2x';
  const canvas = () => sharp({ create: { width: size, height: size, channels: 4, background: transparent } });
  const place = (inset) => ({ top: (LOGO_OFFSET + inset) * scale, left: (LOGO_OFFSET + inset) * scale });

  await canvas()
    .composite([
      { input: await square(LOGO_SIZE * scale).png().toBuffer(), ...place(0) },
      { input: arrow(size, '#f4efe6'), top: 0, left: 0 },
    ])
    .png()
    .toFile(`${web}/public/cursors/default${suffix}.png`);

  await canvas()
    .composite([
      { input: goldDiamond(size), top: 0, left: 0 },
      { input: await square((LOGO_SIZE - 4) * scale).png().toBuffer(), ...place(2) },
      { input: arrow(size, '#e6cf7a'), top: 0, left: 0 },
    ])
    .png()
    .toFile(`${web}/public/cursors/pointer${suffix}.png`);
}

console.log('done');
