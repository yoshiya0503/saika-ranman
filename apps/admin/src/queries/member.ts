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

// 立ち絵 1 枚
export interface MemberImage extends BaseModel {
  member_id: number;
  image: string;
  sort_order: number;
}

export interface Member extends BaseModel {
  slug: string;
  name: string;
  title: string;
  profile: string;
  color: string;
  // 立ち絵。並び順どおり。1 枚目を一覧のカードやトップに使う。画像の API でだけ変わる
  images: MemberImage[];
  details: MemberDetail[];
  links: MemberLink[];
  sort_order: number;
  hero_order: number;
  // トップの整列にだけ使う絵の URL。未登録 (null) なら立ち絵の 1 枚目を使う。画像の API でだけ変わる
  hero_image: string | null;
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

// 立ち絵の操作は、どれも操作後のメンバーを返す。
// フォームの入力途中の内容を消さないよう、取得済みのメンバーは絵 (立ち絵とトップの絵) だけ差し替える。
const useImageMutation = <T,>(id: number, mutationFn: (input: T) => Promise<Member>, done: string, failed: string) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn,
    onSuccess: (member) => {
      queryClient.setQueryData(keys.detail(id), (current: Member | undefined) => current && { ...current, images: member.images, hero_image: member.hero_image });
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: done });
    },
    onError: (e) => createFailedMessage({ status: "error", title: failed }, e),
  });
};

// 立ち絵を 1 枚、いちばん後ろに足す
export const useUploadMemberImage = (id: number) =>
  useImageMutation(
    id,
    (image: File) => {
      const data = new FormData();
      data.append("file", image);
      return axios.post<Member>(`/admin/v1/members/${id}/images`, data).then((r) => r.data);
    },
    "立ち絵を追加しました",
    "立ち絵のアップロードに失敗しました",
  );

export const useDeleteMemberImage = (id: number) =>
  useImageMutation(
    id,
    (imageId: number) => axios.delete<Member>(`/admin/v1/members/${id}/images/${imageId}`).then((r) => r.data),
    "立ち絵を削除しました",
    "立ち絵の削除に失敗しました",
  );

// 立ち絵を、渡した ID の順に並べ替える
export const useReorderMemberImages = (id: number) =>
  useImageMutation(
    id,
    (ids: number[]) => axios.put<Member>(`/admin/v1/members/${id}/images/order`, { ids }).then((r) => r.data),
    "立ち絵を並べ替えました",
    "立ち絵の並べ替えに失敗しました",
  );

// トップの整列に使う絵の差し替え (file あり) と削除 (file なし)
export const useMemberHeroImage = (id: number) =>
  useImageMutation(
    id,
    (file?: File) => {
      if (!file) return axios.delete<Member>(`/admin/v1/members/${id}/hero-image`).then((r) => r.data);
      const data = new FormData();
      data.append("file", file);
      return axios.post<Member>(`/admin/v1/members/${id}/hero-image`, data).then((r) => r.data);
    },
    "トップの絵を変更しました",
    "トップの絵の変更に失敗しました",
  );
