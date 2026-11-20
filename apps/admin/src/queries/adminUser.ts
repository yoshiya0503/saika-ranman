import axios from "axios";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { BaseModel, AdminRole, AdminStatus } from "@/types/common";

// 管理画面に入れる人。Discord でログインすると「承認待ち」で登録される
export interface AdminUser extends BaseModel {
  discord_id: string;
  name: string;
  avatar_url: string;
  role: AdminRole;
  status: AdminStatus;
  login_at?: string;
}

const keys = {
  all: ["adminUsers"] as const,
  list: () => [...keys.all, "list"] as const,
  detail: (id: number) => [...keys.all, "detail", id] as const,
};

export const adminUserQueries = {
  list: () =>
    queryOptions({
      queryKey: keys.list(),
      queryFn: () => axios.get<AdminUser[]>("/admin/v1/admin-users").then((r) => r.data),
    }),
  detail: (id: number) =>
    queryOptions({
      queryKey: keys.detail(id),
      queryFn: () => axios.get<AdminUser>(`/admin/v1/admin-users/${id}`).then((r) => r.data),
    }),
};

export const useUpdateAdminUser = (id: number) => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (adminUser: Pick<AdminUser, "role" | "status">) => axios.put<AdminUser>(`/admin/v1/admin-users/${id}`, adminUser).then((r) => r.data),
    onSuccess: (adminUser) => {
      queryClient.setQueryData(keys.detail(id), adminUser);
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "管理者を更新しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "管理者の更新に失敗しました" }, e),
  });
};

export const useDestroyAdminUser = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: (id: number) => axios.delete(`/admin/v1/admin-users/${id}`),
    onSuccess: (_response, id) => {
      queryClient.removeQueries({ queryKey: keys.detail(id) });
      queryClient.invalidateQueries({ queryKey: keys.list() });
      createMessage({ status: "success", title: "管理者を削除しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "管理者の削除に失敗しました" }, e),
  });
};
