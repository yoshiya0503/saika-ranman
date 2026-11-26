import Avatar from "@mui/material/Avatar";
import Box from "@mui/material/Box";
import type { GridColDef } from "@mui/x-data-grid";
import Status from "@/components/Status";
import Thumbnail from "@/components/Thumbnail";
import type { AdminUser } from "@/queries/adminUser";
import type { Event } from "@/queries/event";
import type { Member } from "@/queries/member";
import type { News } from "@/queries/news";
import type { OshiComment, Round, Team } from "@/queries/oshi";
import type { Stream } from "@/queries/stream";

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
      minWidth: 120,
      renderCell: (params) => (
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, height: "100%" }}>
          <Box sx={{ width: 16, height: 16, flexShrink: 0, borderRadius: "50%", bgcolor: params.value || "transparent", border: "1px solid", borderColor: "divider" }} />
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
  news: (): GridColDef<News>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    { headerName: "画像", field: "image", flex: 0.6, sortable: false },
    { headerName: "タイトル", field: "title", flex: 2.4 },
    {
      headerName: "状態",
      field: "status",
      flex: 0.8,
      sortable: false,
      // 公開日時が無ければ下書き、未来なら予約
      valueGetter: (_value, row) => (!row.published_at ? "draft" : new Date(row.published_at) > new Date() ? "scheduled" : "published"),
    },
    { headerName: "公開日時", field: "published_at", flex: 1.2 },
    { headerName: "更新日時", field: "updated_at", flex: 1.2 },
  ],
  events: (): GridColDef<Event>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    { headerName: "種類", field: "kind", flex: 0.8, renderCell: (params) => <Status type={params.value} /> },
    { headerName: "タイトル", field: "title", flex: 2.2 },
    { headerName: "開始日時", field: "starts_at", flex: 1.2 },
    { headerName: "終了日時", field: "ends_at", flex: 1.2 },
    { headerName: "URL", field: "url", flex: 1.6 },
  ],
  teams: (): GridColDef<Team>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    { headerName: "チーム名", field: "name", flex: 1.4 },
    { headerName: "見分ける名前", field: "slug", flex: 1 },
    { headerName: "推しコメの文言", field: "phrase", flex: 1.4 },
    { headerName: "このサイトのチーム", field: "is_own", flex: 0.9, type: "boolean" },
  ],
  rounds: (): GridColDef<Round>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    { headerName: "シーズン", field: "season", flex: 0.6 },
    { headerName: "第何節", field: "number", flex: 0.6 },
    { headerName: "本配信の URL", field: "stream_url", flex: 2.4 },
    { headerName: "更新日時", field: "updated_at", flex: 1.2 },
  ],
  oshiComments: (): GridColDef<OshiComment>[] => [
    { headerName: "ID", field: "id", flex: 0.4 },
    { headerName: "節", field: "round", flex: 0.9, valueGetter: (_value, row) => (row.round ? `S${row.round.season} 第${row.round.number}節` : "") },
    { headerName: "チーム", field: "team", flex: 1.2, valueGetter: (_value, row) => row.team?.name ?? "" },
    { headerName: "名前", field: "author_name", flex: 1.4 },
    { headerName: "チャンネル ID", field: "author_channel_id", flex: 1.6 },
    { headerName: "コメントした時刻", field: "commented_at", flex: 1.2 },
  ],
  streams: (): GridColDef<Stream>[] => [
    { headerName: "", field: "thumbnail_url", flex: 0.6, sortable: false, renderCell: (params) => <Thumbnail url={params.value} /> },
    { headerName: "状態", field: "status", flex: 0.7, renderCell: (params) => <Status type={params.value} /> },
    { headerName: "メンバー", field: "member", flex: 1, valueGetter: (_value, row) => row.member?.name ?? "" },
    { headerName: "タイトル", field: "title", flex: 3 },
    { headerName: "配信予定", field: "scheduled_at", flex: 1.1 },
    { headerName: "開始", field: "started_at", flex: 1.1 },
    { headerName: "公開", field: "published_at", flex: 1.1 },
  ],
};
