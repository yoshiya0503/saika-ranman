import _ from "lodash";
import { useNavigate, useLocation } from "react-router-dom";
import List from "@mui/material/List";
import ListItem from "@mui/material/ListItem";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import ListItemButton from "@mui/material/ListItemButton";
import type { MenuItem } from "@/config/menu";

type Props = {
  items: MenuItem[];
};

export const Navigation = (props: Props) => {
  const location = useLocation();
  const navigate = useNavigate();

  return (
    <List dense component="nav">
      {_.map(props.items, (item) => (
        <ListItem key={item.href} disablePadding sx={{ px: 1 }}>
          {/* 詳細画面(/members/3)でも、親のメニュー(/members)を選択中にする */}
          <ListItemButton sx={{ borderRadius: 1 }} selected={_.startsWith(location.pathname, item.href)} onClick={() => navigate(item.href)}>
            <ListItemIcon>
              <item.icon fontSize="small" />
            </ListItemIcon>
            <ListItemText primary={item.title} />
          </ListItemButton>
        </ListItem>
      ))}
    </List>
  );
};

export default Navigation;
