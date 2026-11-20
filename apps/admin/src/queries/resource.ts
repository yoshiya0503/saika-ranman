import axios from "axios";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { BaseModel } from "@/types/common";

type Options = {
  // 取得したデータに付ける名前 (例: "teams")
  key: string;
  // API のパス (例: "/admin/v1/teams")
  path: string;
  // 通知に出す呼び名 (例: "チーム")
  label: string;
};

type Params = Record<string, string | number | undefined>;

// createResource は、一覧・1 件・追加・更新・削除がそろった API (/admin/v1/<resource>) の、取得と保存をまとめて作る。
// 画像や取り込みのような、そのリソースだけの操作は、各 queries ファイルで足す。
export const createResource = <T extends BaseModel>({ key, path, label }: Options) => {
  const keys = {
    all: [key] as const,
    lists: () => [key, "list"] as const,
    list: (params: Params = {}) => [key, "list", params] as const,
    detail: (id: number) => [key, "detail", id] as const,
  };

  const queries = {
    // 一覧は 1 回で取れるだけ取る (サーバーの上限は 500 件)
    list: (params: Params = {}) =>
      queryOptions({
        queryKey: keys.list(params),
        queryFn: () => axios.get<T[]>(path, { params: { limit: 500, ...params } }).then((r) => r.data),
      }),
    detail: (id: number) =>
      queryOptions({
        queryKey: keys.detail(id),
        queryFn: () => axios.get<T>(`${path}/${id}`).then((r) => r.data),
        // 編集中に別のウィンドウから戻っただけで、入力途中のフォームが取り直した内容に戻らないようにする
        refetchOnWindowFocus: false,
      }),
  };

  const useCreate = () => {
    const queryClient = useQueryClient();
    const { createMessage, createFailedMessage } = useMessage();
    return useMutation({
      mutationFn: (input: Partial<T>) => axios.post<T>(path, input).then((r) => r.data),
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: keys.lists() });
        createMessage({ status: "success", title: `${label}を追加しました` });
      },
      onError: (e) => createFailedMessage({ status: "error", title: `${label}の追加に失敗しました` }, e),
    });
  };

  const useUpdate = (id: number) => {
    const queryClient = useQueryClient();
    const { createMessage, createFailedMessage } = useMessage();
    return useMutation({
      mutationFn: (input: Partial<T>) => axios.put<T>(`${path}/${id}`, input).then((r) => r.data),
      onSuccess: (row) => {
        // 返ってきた保存後の内容をそのまま詳細に使い、一覧だけ取り直す
        queryClient.setQueryData(keys.detail(id), row);
        queryClient.invalidateQueries({ queryKey: keys.lists() });
        createMessage({ status: "success", title: `${label}を保存しました` });
      },
      onError: (e) => createFailedMessage({ status: "error", title: `${label}の保存に失敗しました` }, e),
    });
  };

  const useDestroy = () => {
    const queryClient = useQueryClient();
    const { createMessage, createFailedMessage } = useMessage();
    return useMutation({
      mutationFn: (id: number) => axios.delete(`${path}/${id}`),
      onSuccess: (_response, id) => {
        queryClient.removeQueries({ queryKey: keys.detail(id) });
        queryClient.invalidateQueries({ queryKey: keys.lists() });
        createMessage({ status: "success", title: `${label}を削除しました` });
      },
      onError: (e) => createFailedMessage({ status: "error", title: `${label}の削除に失敗しました` }, e),
    });
  };

  return { keys, path, label, queries, useCreate, useUpdate, useDestroy };
};

export type Resource<T extends BaseModel> = ReturnType<typeof createResource<T>>;
