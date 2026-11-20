import Avatar from "@mui/material/Avatar";
import Box from "@mui/material/Box";
import type { GridColDef } from "@mui/x-data-grid";
import Status from "@/components/Status";
import Thumbnail from "@/components/Thumbnail";
import type { AdminUser } from "@/queries/adminUser";
import type { Member } from "@/queries/member";

export const columns = {
  members: (): GridColDef<Member>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    {
      headerName: "立ち絵",
      field: "images",
      flex: 0.9,
      sortable: false,
      // 1 枚目(カードやトップに使う絵)と、枚数
      renderCell: (params) => (
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, height: "100%" }}>
          <Thumbnail url={params.row.images[0]?.image} />
          {params.row.images.length > 1 && `${params.row.images.length}枚`}
        </Box>
      ),
    },
    { headerName: "名前", field: "name", flex: 1.2 },
    { headerName: "二つ名", field: "title", flex: 1 },
    { headerName: "URL用の名前", field: "slug", flex: 1 },
    {
      headerName: "カラー",
      field: "color",
      flex: 0.8,
      renderCell: (params) => (
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, height: "100%" }}>
          <Box sx={{ width: 16, height: 16, borderRadius: "50%", bgcolor: params.value || "transparent", border: "1px solid", borderColor: "divider" }} />
          {params.value}
        </Box>
      ),
    },
    { headerName: "一覧の順", field: "sort_order", flex: 0.6 },
    { headerName: "トップの順", field: "hero_order", flex: 0.6 },
    { headerName: "更新日時", field: "updated_at", flex: 1.2 },
  ],
  adminUsers: (): GridColDef<AdminUser>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    {
      headerName: "",
      field: "avatar_url",
      flex: 0.4,
      sortable: false,
      renderCell: (params) => (
        <Box sx={{ display: "flex", alignItems: "center", height: "100%" }}>
          <Avatar src={params.value} sx={{ width: 32, height: 32 }} />
        </Box>
      ),
    },
    { headerName: "名前", field: "name", flex: 1.2 },
    { headerName: "Discord ID", field: "discord_id", flex: 1.2 },
    { headerName: "権限", field: "role", flex: 0.8, renderCell: (params) => <Status type={params.value} /> },
    { headerName: "状態", field: "status", flex: 0.8 },
    { headerName: "最終ログイン", field: "login_at", flex: 1.2 },
  ],
};
