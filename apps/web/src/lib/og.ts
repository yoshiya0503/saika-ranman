// X などに貼られたときに出る絵(1200×630)を作る。メンバーの絵を横に並べ、左上にロゴを置く。
import sharp, { type OverlayOptions } from 'sharp';
import logo from '../assets/logo.webp?inline';

const WIDTH = 1200;
const HEIGHT = 630;
/** 絵の高さの上限と、並びの幅の上限 */
const ART_HEIGHT = 590;
const LINEUP_WIDTH = 1140;
/** 隣どうしを重ねる割合(絵の幅に対して) */
const OVERLAP = 0.14;
const LOGO_SIZE = 150;

// サイトの背景と同じ、紅から墨への色
const BACKGROUND = Buffer.from(
  `<svg xmlns="http://www.w3.org/2000/svg" width="${WIDTH}" height="${HEIGHT}">
    <defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#990100"/><stop offset="0.6" stop-color="#2a2a2a"/><stop offset="1" stop-color="#161616"/>
    </linearGradient></defs>
    <rect width="100%" height="100%" fill="url(#g)"/>
    <rect x="14" y="14" width="${WIDTH - 28}" height="${HEIGHT - 28}" fill="none" stroke="#c9a227" stroke-width="2"/>
  </svg>`,
);

/** 絵(左から並べる順)を受け取り、PNG を返す。絵が無ければ、背景とロゴだけになる。 */
export async function ogImage(arts: Buffer[]): Promise<Buffer> {
  const sizes = await Promise.all(arts.map((art) => sharp(art).metadata()));
  // まず上限の高さで並べてみて、横に入りきらなければ全体を縮める
  const widths = sizes.map((size) => (size.width / size.height) * ART_HEIGHT);
  const overlaps = widths.slice(1).map((width, i) => Math.min(width, widths[i]) * OVERLAP);
  const total = widths.reduce((sum, width) => sum + width, 0) - overlaps.reduce((sum, overlap) => sum + overlap, 0);
  const scale = Math.min(1, LINEUP_WIDTH / total);
  const height = Math.round(ART_HEIGHT * scale);

  let left = (WIDTH - total * scale) / 2;
  const layers: OverlayOptions[] = [];
  for (const [i, art] of arts.entries()) {
    const input = await sharp(art).resize({ height }).png().toBuffer();
    layers.push({ input, left: Math.round(left), top: HEIGHT - height - 16 });
    left += (widths[i] - (overlaps[i] ?? 0)) * scale;
  }
  const mark = await sharp(Buffer.from(logo.split(',')[1], 'base64')).resize(LOGO_SIZE, LOGO_SIZE).png().toBuffer();
  layers.push({ input: mark, left: 34, top: 34 });

  return sharp(BACKGROUND).composite(layers).png().toBuffer();
}

/** サーバーにある絵(/uploads/…)を取る。取れなかった絵は並べない。 */
export async function fetchArts(urls: (string | undefined)[]): Promise<Buffer[]> {
  const base = process.env.API_URL ?? 'http://localhost:8090';
  const arts = await Promise.all(
    urls.map(async (url) => {
      if (!url) return null;
      const response = await fetch(new URL(url, base)).catch(() => null);
      return response?.ok ? Buffer.from(await response.arrayBuffer()) : null;
    }),
  );
  return arts.filter((art) => art !== null);
}

export function pngResponse(image: Buffer): Response {
  return new Response(new Uint8Array(image), { headers: { 'Content-Type': 'image/png', 'Cache-Control': 'public, max-age=3600' } });
}
