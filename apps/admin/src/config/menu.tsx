import PersonIcon from "@mui/icons-material/PersonRounded";
import SupervisedUserCircleIcon from "@mui/icons-material/SupervisedUserCircleRounded";
import type { AdminRole } from "@/types/common";

export type MenuItem = {
  title: string;
  href: string;
  icon: typeof PersonIcon;
  // 指定すると、その権限の人にだけ出す
  role?: AdminRole;
};

export const menu = {
  systemMenus: [
    { title: "メンバー", href: "/members", icon: PersonIcon },
    { title: "管理者", href: "/admin-users", icon: SupervisedUserCircleIcon, role: "owner" },
  ] as MenuItem[],
};
