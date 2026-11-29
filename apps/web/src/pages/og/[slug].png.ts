// メンバーのページが貼られたときに出る絵: その人の立ち絵。
import type { APIRoute } from 'astro';
import { getMembers, mainImage } from '../../data/members';
import { fetchArts, ogImage, pngResponse } from '../../lib/og';

export const GET: APIRoute = async ({ params }) => {
  const member = (await getMembers()).find((m) => m.slug === params.slug);
  if (!member) return new Response(null, { status: 404 });
  return pngResponse(await ogImage(await fetchArts([mainImage(member)])));
};
