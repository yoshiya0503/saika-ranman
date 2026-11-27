import InfoIcon from "@mui/icons-material/InfoRounded";
import ArticleIcon from "@mui/icons-material/ArticleRounded";
import EventIcon from "@mui/icons-material/EventRounded";
import FavoriteIcon from "@mui/icons-material/FavoriteRounded";
import FlagIcon from "@mui/icons-material/FlagRounded";
import GroupsIcon from "@mui/icons-material/GroupsRounded";
import LiveTvIcon from "@mui/icons-material/LiveTvRounded";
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
  // サイトに出す内容
  siteMenus: [
    { title: "チーム紹介", href: "/about", icon: InfoIcon },
    { title: "メンバー", href: "/members", icon: PersonIcon },
    { title: "ニュース", href: "/news", icon: ArticleIcon },
    { title: "予定", href: "/events", icon: EventIcon },
    { title: "配信", href: "/streams", icon: LiveTvIcon },
  ] as MenuItem[],
  // 推しコメの集計
  oshiMenus: [
    { title: "チーム", href: "/teams", icon: GroupsIcon },
    { title: "節", href: "/rounds", icon: FlagIcon },
    { title: "推しコメ", href: "/oshi-comments", icon: FavoriteIcon },
  ] as MenuItem[],
  systemMenus: [{ title: "管理者", href: "/admin-users", icon: SupervisedUserCircleIcon, role: "owner" }] as MenuItem[],
};
