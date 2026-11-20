import axios from "axios";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { BaseModel } from "@/types/common";

// 「誕生日|6月7日」のような、見出しと内容の 1 行
export interface MemberDetail {
  label: string;
  value: string;
}

export type MemberLinkKind = "youtube" | "x" | "raidori" | "booth" | "other";

// 外部リンク。サイトでは種類からアイコンを決める
export interface MemberLink {
  kind: MemberLinkKind;
  // 種類が「その他」のときの表示名
  label: string;
  url: string;
}

export interface Member extends BaseModel {
  slug: string;
  name: string;
  title: string;
  profile: string;
  color: string;
  // 立ち絵の URL。未登録なら null。画像の API でだけ変わる
  image: string | null;
  details: MemberDetail[];
  links: MemberLink[];
  sort_order: number;
  hero_order: number;
}

// 取得したデータに付ける名前。["members"] で始まるものをまとめて扱える
const keys = {
  all: ["members"] as const,
  list: () => [...keys.all, "list"] as const,
  detail: (id: number) => [...keys.all, "detail", id] as const,
};

export const memberQueries = {
  list: () =>
    queryOptions({
      queryKey: keys.list(),
      queryFn: () => axios.get<Member[]>("/admin/v1/members").then((r) => r.data),
    }),
  detail: (id: number) =>
    queryOptions({
      queryKey: keys.detail(id),
      queryFn: () => axios.get<Member>(`/admin/v1/members/${id}`).then((r) => r.data),
      // 編集中に別のウィンドウから戻っただけで、入力途中のフォームが取り直した内容に戻らないようにする
      refetchOnWindowFocus: false,
    }),
};

export const useCreateMember = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (member: Partial<Member>) => axios.post<Member>("/admin/v1/members", member).then((r) => r.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "メンバーを追加しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "メンバーの追加に失敗しました" }, e),
  });
};

export const useUpdateMember = (id: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (member: Partial<Member>) => axios.put<Member>(`/admin/v1/members/${id}`, member).then((r) => r.data),
    onSuccess: (member) => {
      // 返ってきた保存後の内容をそのまま詳細に使い、一覧だけ取り直す
      queryClient.setQueryData(keys.detail(id), member);
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "メンバーを保存しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "メンバーの保存に失敗しました" }, e),
  });
};

export const useDestroyMember = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (id: number) => axios.delete(`/admin/v1/members/${id}`),
    onSuccess: (_response, id) => {
      queryClient.removeQueries({ queryKey: keys.detail(id) });
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "メンバーを削除しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "メンバーの削除に失敗しました" }, e),
  });
};

export const useUploadMemberImage = (id: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (image: File) => {
      const data = new FormData();
      data.append("file", image);
      return axios.post<Member>(`/admin/v1/members/${id}/image`, data).then((r) => r.data);
    },
    onSuccess: (member) => {
      // フォームの入力途中の内容を消さないよう、立ち絵の URL だけ差し替える
      queryClient.setQueryData(keys.detail(id), (current: Member | undefined) => current && { ...current, image: member.image });
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "立ち絵を差し替えました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "立ち絵のアップロードに失敗しました" }, e),
  });
};

export const useDeleteMemberImage = (id: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: () => axios.delete<Member>(`/admin/v1/members/${id}/image`).then((r) => r.data),
    onSuccess: () => {
      queryClient.setQueryData(keys.detail(id), (current: Member | undefined) => current && { ...current, image: null });
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "立ち絵を削除しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "立ち絵の削除に失敗しました" }, e),
  });
};
