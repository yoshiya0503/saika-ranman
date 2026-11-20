import _ from "lodash";
import { Suspense } from "react";
import { Navigate, useLocation } from "react-router-dom";
import Box from "@mui/material/Box";
import Divider from "@mui/material/Divider";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import { QueryErrorResetBoundary, useSuspenseQuery } from "@tanstack/react-query";
import Account from "@/components/Account";
import ErrorBoundary from "@/components/ErrorBoundary";
import Loading from "@/components/Loading";
import Logo from "@/components/Logo";
import Message from "@/components/Message";
import Navigation from "@/components/Navigation";
import Sidebar from "@/components/Sidebar";
import { menu } from "@/config";
import { authQueries, useLogout } from "@/queries/authentication";
import { useStore } from "@/stores";

type Props = {
  title: string;
  children: React.ReactNode;
};

// サイドバー付きの共通レイアウト。ログインしていなければログイン画面へ送る。
// 中身(children)の取得待ちと失敗の表示もここで受け持つので、各ページは取得して描くだけでよい。
const Layout = (props: Props) => {
  const location = useLocation();
  const { data: me } = useSuspenseQuery(authQueries.me());
  const logout = useLogout();
  const message = useStore((state) => state.message);
  const removeMessage = useStore((state) => state.removeMessage);
  const isOpenMessage = useStore((state) => state.isOpenMessage);

  if (!me) {
    return <Navigate to="/authentication" replace />;
  }

  const items = _.filter(menu.systemMenus, (item) => !item.role || item.role === me.role);

  return (
    <Box sx={{ display: "flex" }}>
      <Sidebar>
        <Stack sx={{ p: 3 }} spacing={3}>
          <Logo />
          <Account account={me} onLogout={() => logout.mutate()} />
        </Stack>
        <Divider variant="middle" sx={{ mb: 1 }} />
        <Navigation items={items} />
      </Sidebar>
      <Box component="main" sx={{ flexGrow: 1, minWidth: 0, p: 4 }}>
        <Typography variant="h5" fontWeight={700} gutterBottom>
          {props.title}
        </Typography>
        <QueryErrorResetBoundary>
          {({ reset }) => (
            // ページを移ったら、前のページのエラー表示を引きずらない
            <ErrorBoundary key={location.pathname} onReset={reset}>
              <Suspense fallback={<Loading />}>{props.children}</Suspense>
            </ErrorBoundary>
          )}
        </QueryErrorResetBoundary>
      </Box>
      <Message open={isOpenMessage} message={message} onCloseMessage={removeMessage} />
    </Box>
  );
};

export default Layout;
