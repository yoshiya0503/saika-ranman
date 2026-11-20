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

// リンクの上では、ロゴの外側にゴールドのひし形の縁を付ける。
const goldDiamond = (size) =>
  Buffer.from(
    `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 32 32">` +
      `<path d="M16 0 32 16 16 32 0 16Z" fill="#e6cf7a"/></svg>`,
  );

for (const scale of [1, 2]) {
  const size = 32 * scale;
  const suffix = scale === 1 ? '' : '@2x';
  await square(size).png().toFile(`${web}/public/cursors/default${suffix}.png`);

  const inset = 3 * scale;
  const inner = await square(size - inset * 2).png().toBuffer();
  await sharp(goldDiamond(size))
    .composite([{ input: inner, top: inset, left: inset }])
    .png()
    .toFile(`${web}/public/cursors/pointer${suffix}.png`);
}

console.log('done');
