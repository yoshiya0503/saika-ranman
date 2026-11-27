import axios from "axios";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { BaseModel } from "@/types/common";

// チーム紹介の文章。行は 1 つだけ。文章は、空行が段落の区切りになる
export interface About extends BaseModel {
  // トップに出す短い紹介
  summary: string;
  // チーム紹介のページの「彩華爛漫とは」
  description: string;
  league_name: string;
  league_url: string;
  league_description: string;
  // 「推しコメとは」。合言葉そのものは、チームの「判定する文言」を出す
  oshi_description: string;
  // 推しコメの特典。「3回 / オリジナルスマホ壁紙」のような、回数と内容
  oshi_rewards: { label: string; value: string }[];
  // いちばんの特典 (総数で決まるものなど)。大きく出す。名前が空なら出さない
  oshi_special_title: string;
  oshi_special_description: string;
  // 特典の下に添える文 (受け取り方など)
  oshi_reward_note: string;
}

const key = ["about"] as const;

export const aboutQuery = () =>
  queryOptions({
    queryKey: key,
    queryFn: () => axios.get<About>("/admin/v1/about").then((r) => r.data),
    // 編集中に別のウィンドウから戻っただけで、入力途中のフォームが取り直した内容に戻らないようにする
    refetchOnWindowFocus: false,
  });

export const useUpdateAbout = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (about: Partial<About>) => axios.put<About>("/admin/v1/about", about).then((r) => r.data),
    onSuccess: (about) => {
      queryClient.setQueryData(key, about);
      createMessage({ status: "success", title: "チーム紹介を保存しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "チーム紹介の保存に失敗しました" }, e),
  });
};
