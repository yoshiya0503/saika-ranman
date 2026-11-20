import { useSearchParams } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import { authQueries, useDevLogin } from "@/queries/authentication";

// Discord から戻ってきたときに、ログインできなかった理由が status に入っている
const reasons: Record<string, string> = {
  pending: "Discord での確認はできましたが、まだ承認されていません。オーナーに承認を頼んでください。",
  suspended: "このアカウントは停止されています。",
  failed: "ログインに失敗しました。もう一度お試しください。",
};

export const useLogin = () => {
  const [params] = useSearchParams();
  const { data: me } = useSuspenseQuery(authQueries.me());
  const { data: authConfig } = useSuspenseQuery(authQueries.config());
  const devLogin = useDevLogin();

  // Discord のログインは画面ごと Discord へ移る。戻り先はサーバーが決める
  const onDiscordLogin = () => {
    window.location.href = "/api/admin/v1/auth/discord";
  };

  return { me, authConfig, reason: reasons[params.get("status") ?? ""], onDiscordLogin, onDevLogin: () => devLogin.mutate() };
};

export default useLogin;
