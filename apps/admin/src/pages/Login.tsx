import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import { Navigate } from "react-router-dom";
import { useLogin } from "@/hooks/useLogin";
import CenterLayout from "@/layouts/CenterLayout";

const Login = () => {
  const { me, authConfig, reason, onDiscordLogin, onDevLogin } = useLogin();

  // ログイン済みなら、ログイン画面は出さない
  if (me) return <Navigate to="/" replace />;

  return (
    <CenterLayout>
      <Card sx={{ maxWidth: 420, width: "90vw", p: 2 }} variant="outlined">
        <CardContent>
          <Stack spacing={3}>
            <Stack spacing={0.5} alignItems="center">
              <Typography variant="h4" color="primary" sx={{ fontFamily: '"Hiragino Mincho ProN", "Yu Mincho", serif', fontWeight: 700, letterSpacing: "0.2em" }}>
                彩華爛漫
              </Typography>
              <Typography variant="body2" color="text.secondary">
                管理画面
              </Typography>
            </Stack>
            {reason && <Alert severity="warning">{reason}</Alert>}
            <Button variant="contained" size="large" onClick={onDiscordLogin} disabled={!authConfig?.discord}>
              Discord でログイン
            </Button>
            {authConfig && !authConfig.discord && (
              <Typography variant="caption" color="text.secondary">
                このサーバーには Discord ログインが設定されていません。
              </Typography>
            )}
            {authConfig?.dev_login && (
              <Button variant="outlined" color="secondary" onClick={onDevLogin}>
                開発用ログイン
              </Button>
            )}
          </Stack>
        </CardContent>
      </Card>
    </CenterLayout>
  );
};

export default Login;
