import axios from "axios";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { Member } from "@/queries/member";
import { createResource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

// メンバーの YouTube の配信や動画 1 本。YouTube から自動で取った写しで、管理画面からは書かない
export interface Stream extends BaseModel {
  member_id: number;
  video_id: string;
  title: string;
  thumbnail_url: string;
  status: "live" | "upcoming" | "archive";
  scheduled_at: string | null;
  started_at: string | null;
  ended_at: string | null;
  published_at: string;
  member?: Member;
}

// 使うのは一覧だけ (追加・更新・削除の API は無い)
export const streams = createResource<Stream>({ key: "streams", path: "/admin/v1/streams", label: "配信" });

export interface StreamsSyncResult {
  // 取りにいったメンバーの数
  members: number;
  // そのうち、取れなかったメンバーの数
  failed: number;
  // いま持っている配信と動画の数
  streams: number;
}

// YouTube からいますぐ取り直す (ふだんはサーバーが数分おきに自動で取る)
export const useSyncStreams = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: () => axios.post<StreamsSyncResult>("/admin/v1/streams/sync").then((r) => r.data),
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: streams.keys.lists() });
      createMessage({
        status: result.failed > 0 ? "warning" : "success",
        title: "YouTube から取り直しました",
        description: `メンバー ${result.members} 人のうち ${result.members - result.failed} 人ぶんを取得。配信と動画は ${result.streams} 本です。`,
      });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "YouTube からの取得に失敗しました" }, e),
  });
};
