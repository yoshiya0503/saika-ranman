import type { APIRoute } from 'astro';

// 覚えているページを全部捨てる。管理画面で保存があったときに、Go のサーバー(apps/server)が呼ぶ。
// Go のサーバーは /internal/ 以下を外へ出さないので、外からは呼べない。
export const POST: APIRoute = async ({ cache }) => {
  await cache.invalidate({ tags: ['site'] });
  return new Response(null, { status: 204 });
};
