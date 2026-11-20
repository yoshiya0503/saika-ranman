import _ from "lodash";
import { Navigate } from "react-router-dom";
import Box from "@mui/material/Box";
import Divider from "@mui/material/Divider";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import Account from "@/components/Account";
import Logo from "@/components/Logo";
import Message from "@/components/Message";
import Navigation from "@/components/Navigation";
import Sidebar from "@/components/Sidebar";
import { menu } from "@/config";
import { useLoadOnce } from "@/hooks/useLoad";
import { useStore } from "@/stores";

type Props = {
  title: string;
  children: React.ReactNode;
};

// サイドバー付きの共通レイアウト。ログインしていなければログイン画面へ送る
const Layout = (props: Props) => {
  const getMe = useStore((state) => state.getMe);
  const logout = useStore((state) => state.logout);
  const message = useStore((state) => state.message);
  const removeMessage = useStore((state) => state.removeMessage);
  const isOpenMessage = useStore((state) => state.isOpenMessage);

  useLoadOnce("me", getMe);
  const me = useStore((state) => state.me);

  if (!me) {
    return <Navigate to="/authentication" replace />;
  }

  const items = _.filter(menu.systemMenus, (item) => !item.role || item.role === me.role);

  return (
    <Box sx={{ display: "flex" }}>
      <Sidebar>
        <Stack sx={{ p: 3 }} spacing={3}>
          <Logo />
          <Account account={me} onLogout={logout} />
        </Stack>
        <Divider variant="middle" sx={{ mb: 1 }} />
        <Navigation items={items} />
      </Sidebar>
      <Box component="main" sx={{ flexGrow: 1, minWidth: 0, p: 4 }}>
        <Typography variant="h5" fontWeight={700} gutterBottom>
          {props.title}
        </Typography>
        {props.children}
      </Box>
      <Message open={isOpenMessage} message={message} onCloseMessage={removeMessage} />
    </Box>
  );
};

export default Layout;
