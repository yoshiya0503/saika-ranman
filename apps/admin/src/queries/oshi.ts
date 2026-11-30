import axios from "axios";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import { createResource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

// リーグに参加しているチーム。phrase が、そのチームへの推しコメと判定する文言
export interface Team extends BaseModel {
  slug: string;
  name: string;
  phrase: string;
  // このサイトのチーム (彩華爛漫) かどうか。サイトに出すのはこのチームへの推しコメだけ
  is_own: boolean;
}

// リーグ戦の 1 節。推しコメは節ごとに 1 人 1 回だけ数える
export interface Round extends BaseModel {
  season: number;
  number: number;
  stream_url: string;
}

// 有効になった推しコメ (1 つの節につき 1 人 1 件)
export interface OshiComment extends BaseModel {
  round_id: number;
  team_id: number;
  author_channel_id: string;
  author_name: string;
  commented_at: string;
  round?: Round;
  team?: Team;
}

export const teams = createResource<Team>({ key: "teams", path: "/admin/v1/teams", label: "チーム" });
export const rounds = createResource<Round>({ key: "rounds", path: "/admin/v1/rounds", label: "節" });
// 推しコメは取り込みでできるので、使うのは一覧と削除だけ
export const oshiComments = createResource<OshiComment>({ key: "oshiComments", path: "/admin/v1/oshi-comments", label: "推しコメ" });

export interface ImportResult {
  // CSV のコメントの数
  total: number;
  // どこかのチームへの推しコメと判定された数
  matched: number;
  // その人のその節の推しコメとして、新しく採用された数
  recorded: number;
}

// 節に、本配信のチャットの CSV を取り込む
export const useImportOshiComments = (roundId: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (file: File) => {
      const data = new FormData();
      data.append("file", file);
      return axios.post<ImportResult>(`/admin/v1/rounds/${roundId}/comments/import`, data).then((r) => r.data);
    },
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: oshiComments.keys.lists() });
      createMessage({
        status: "success",
        title: "チャットを取り込みました",
        description: `コメント ${result.total} 件のうち、推しコメは ${result.matched} 件。新しく ${result.recorded} 件を記録しました。`,
      });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "チャットの取り込みに失敗しました" }, e),
  });
};

// 節に、推しコメしてくれた人の名前の一覧 (1 行に 1 人) を入れる
export const useImportSupporterNames = (roundId: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (names: string) => axios.post<ImportResult>(`/admin/v1/rounds/${roundId}/supporters/import`, { names }).then((r) => r.data),
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: oshiComments.keys.lists() });
      createMessage({
        status: "success",
        title: "名前を入れました",
        description: `${result.total} 人のうち、新しく ${result.recorded} 人を記録しました。`,
      });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "名前の取り込みに失敗しました" }, e),
  });
};
