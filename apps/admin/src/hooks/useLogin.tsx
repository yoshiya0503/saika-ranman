import { useSearchParams } from "react-router-dom";
import { useLoadOnce } from "@/hooks/useLoad";
import { useStore } from "@/stores";

// Discord から戻ってきたときに、ログインできなかった理由が status に入っている
const reasons: Record<string, string> = {
  pending: "Discord での確認はできましたが、まだ承認されていません。オーナーに承認を頼んでください。",
  suspended: "このアカウントは停止されています。",
  failed: "ログインに失敗しました。もう一度お試しください。",
};

export const useLogin = () => {
  const [params] = useSearchParams();
  const getMe = useStore((state) => state.getMe);
  const getAuthConfig = useStore((state) => state.getAuthConfig);
  const devLogin = useStore((state) => state.devLogin);

  useLoadOnce("me", getMe);
  useLoadOnce("authConfig", getAuthConfig);
  const me = useStore((state) => state.me);
  const authConfig = useStore((state) => state.authConfig);

  // Discord のログインは画面ごと Discord へ移る。戻り先はサーバーが決める
  const onDiscordLogin = () => {
    window.location.href = "/api/admin/v1/auth/discord";
  };

  return { me, authConfig, reason: reasons[params.get("status") ?? ""], onDiscordLogin, onDevLogin: devLogin };
};

export default useLogin;
