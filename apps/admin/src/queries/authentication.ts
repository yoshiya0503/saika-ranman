import axios from "axios";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import useMessage from "@/hooks/useMessage";
import type { AdminUser } from "@/queries/adminUser";

// サーバーで使えるログイン方法
export interface AuthConfig {
  discord: boolean;
  dev_login: boolean;
}

export const authQueries = {
  // ログイン中の管理者。ログインしていなければ null
  me: () =>
    queryOptions({
      queryKey: ["me"],
      queryFn: async (): Promise<AdminUser | null> => {
        try {
          const response = await axios.get("/admin/v1/auth/me");
          return response.data.me;
        } catch (e) {
          if (axios.isAxiosError(e) && e.response?.status === 401) return null;
          throw e;
        }
      },
      // ログインやログアウトのときに自分で書き換えるので、勝手には取り直さない
      staleTime: Infinity,
    }),
  config: () =>
    queryOptions({
      queryKey: ["authConfig"],
      queryFn: () => axios.get<AuthConfig>("/admin/v1/auth/config").then((r) => r.data),
      staleTime: Infinity,
    }),
};

export const useDevLogin = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: () => axios.post<{ me: AdminUser }>("/admin/v1/auth/dev-login").then((r) => r.data.me),
    onSuccess: (me) => {
      queryClient.setQueryData(authQueries.me().queryKey, me);
      createMessage({ status: "success", title: "ログインに成功しました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "ログインに失敗しました" }, e),
  });
};

export const useLogout = () => {
  const queryClient = useQueryClient();
  const { createMessage, createFailedMessage } = useMessage();
  return useMutation({
    mutationFn: () => axios.post("/admin/v1/auth/logout"),
    onSuccess: () => {
      // 次にログインした人に前の人のデータを見せないよう、取得済みのデータを全部捨てる
      queryClient.clear();
      queryClient.setQueryData(authQueries.me().queryKey, null);
      createMessage({ status: "success", title: "ログアウトしました" });
    },
    onError: (e) => createFailedMessage({ status: "error", title: "ログアウトに失敗しました" }, e),
  });
};
