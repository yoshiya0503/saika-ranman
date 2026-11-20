import { use } from "react";
import { useLocation } from "react-router-dom";

// name ごとに、いま有効な取得(Promise)を 1 つだけ覚えておく
const loads = new Map<string, { version: string; promise: Promise<unknown> }>();

const load = (name: string, version: string, loader: () => Promise<unknown>) => {
  const current = loads.get(name);
  if (current?.version === version) return current.promise;
  const promise = loader();
  loads.set(name, { version, promise });
  return promise;
};

// サーバーからの取得が終わるまで、use() で描画を待たせる(待っているあいだは Suspense の fallback が出る)。
// 取得した値はストアに入るので、呼んだ側はストアから読む。
//
// use() に渡す Promise は、描画のたびに作り直すと取得が終わらなくなるので、同じ version のあいだは使い回す。
// version が変わると取り直す。

// useLoad は、画面を開くたび(ページを移動するたび)に取り直す。
export const useLoad = (name: string, loader: () => Promise<unknown>) => {
  const location = useLocation();
  use(load(name, location.key, loader));
};

// useLoadOnce は、アプリを開いてから 1 回だけ取得する(ログイン中の管理者など)。
export const useLoadOnce = (name: string, loader: () => Promise<unknown>) => {
  use(load(name, "once", loader));
};

export default useLoad;
