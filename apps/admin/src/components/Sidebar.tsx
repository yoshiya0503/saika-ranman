import Drawer from "@mui/material/Drawer";
import { colors } from "@/theme";

type Props = {
  children: React.ReactNode;
};

export const sidebarWidth = 240;

export const Sidebar = (props: Props) => (
  <Drawer
    variant="permanent"
    anchor="left"
    sx={{ width: sidebarWidth, flexShrink: 0 }}
    slotProps={{
      paper: {
        sx: {
          width: sidebarWidth,
          backgroundColor: "primary.main",
          color: colors.paper,
          "& .MuiListItemIcon-root": { color: colors.paper, minWidth: 36 },
          "& .MuiListItemButton-root.Mui-selected": { backgroundColor: "rgba(0, 0, 0, 0.25)" },
          "& .MuiDivider-root": { borderColor: "rgba(244, 239, 230, 0.3)" },
        },
      },
    }}
  >
    <nav>{props.children}</nav>
  </Drawer>
);

export default Sidebar;
