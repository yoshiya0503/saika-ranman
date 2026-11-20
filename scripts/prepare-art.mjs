// 立ち絵の透明な余白を切り落とし、縮小して WebP にする。
// 使い方: node scripts/prepare-art.mjs <元画像> <出力先.webp> [長辺のピクセル数]
import sharp from 'sharp';

const [input, output, maxEdge = '1800'] = process.argv.slice(2);
if (!input || !output) {
  console.error('usage: node scripts/prepare-art.mjs <input> <output.webp> [maxEdge]');
  process.exit(1);
}

const edge = Number(maxEdge);
const info = await sharp(input, { limitInputPixels: false })
  .trim()
  .resize({ width: edge, height: edge, fit: 'inside', withoutEnlargement: true })
  .webp({ quality: 88, alphaQuality: 95 })
  .toFile(output);

console.log(`${output}: ${info.width}x${info.height}, ${Math.round(info.size / 1024)}KB`);
