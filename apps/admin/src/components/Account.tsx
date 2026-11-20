import LogoutIcon from "@mui/icons-material/LogoutRounded";
import Avatar from "@mui/material/Avatar";
import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import type { AdminUser } from "@/queries/adminUser";

type Props = {
  account: AdminUser;
  onLogout: () => void;
};

export const Account = (props: Props) => (
  <Stack spacing={1.5}>
    <Stack direction="row" spacing={1} alignItems="center">
      <Avatar src={props.account.avatar_url} sx={{ width: 28, height: 28 }} />
      <Typography variant="body2">{props.account.name}</Typography>
    </Stack>
    <Button variant="outlined" size="small" color="inherit" onClick={props.onLogout} startIcon={<LogoutIcon />}>
      ログアウト
    </Button>
  </Stack>
);

export default Account;
