import axios from "axios";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import { createResource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

export interface News extends BaseModel {
  title: string;
  body: string;
  // 画像の URL。未登録なら null。画像の API でだけ変わる
  image: string | null;
  // 公開する日時。null なら下書き、未来なら予約
  published_at: string | null;
}

export const news = createResource<News>({ key: "news", path: "/admin/v1/news", label: "ニュース" });

// 画像の差し替え (file あり) と削除 (file なし)。フォームの入力途中の内容を消さないよう、取得済みの 1 件は画像だけ差し替える
export const useNewsImage = (id: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (file?: File) => {
      if (!file) return axios.delete<News>(`/admin/v1/news/${id}/image`).then((r) => r.data);
      const data = new FormData();
      data.append("file", file);
      return axios.post<News>(`/admin/v1/news/${id}/image`, data).then((r) => r.data);
    },
    onSuccess: (row) => {
      queryClient.setQueryData(news.keys.detail(id), (current: News | undefined) => current && { ...current, image: row.image });
      queryClient.invalidateQueries({ queryKey: news.keys.lists() });
      createMessage({ status: "success", title: row.image ? "画像を差し替えました" : "画像を削除しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "画像の変更に失敗しました" }, e),
  });
};
