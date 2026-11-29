// サイトのページが貼られたときに出る絵: トップと同じ並びの全員。
import type { APIRoute } from 'astro';
import { getMembers, heroImage, inHeroOrder } from '../data/members';
import { fetchArts, ogImage, pngResponse } from '../lib/og';

export const GET: APIRoute = async () => {
  const members = inHeroOrder(await getMembers());
  return pngResponse(await ogImage(await fetchArts(members.map(heroImage))));
};
