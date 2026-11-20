import Chip from "@mui/material/Chip";

type Props = {
  type?: string;
};

const labels: Record<string, { label: string; color: "default" | "success" | "warning" | "error" | "primary" }> = {
  // 管理者の状態
  pending: { label: "承認待ち", color: "warning" },
  active: { label: "有効", color: "success" },
  suspended: { label: "停止中", color: "error" },
  // 管理者の権限
  owner: { label: "オーナー", color: "primary" },
  editor: { label: "編集者", color: "default" },
  // ニュースの状態
  draft: { label: "下書き", color: "default" },
  scheduled: { label: "予約", color: "warning" },
  published: { label: "公開中", color: "success" },
  // 配信の状態
  live: { label: "配信中", color: "error" },
  upcoming: { label: "配信予定", color: "warning" },
  archive: { label: "終了・動画", color: "default" },
  // 予定の種類
  match: { label: "リーグ戦", color: "primary" },
  stream: { label: "配信", color: "default" },
  event: { label: "イベント", color: "warning" },
};

export const Status = (props: Props) => {
  const status = labels[props.type ?? ""];
  if (!status) return null;
  return <Chip variant="outlined" size="small" color={status.color} label={status.label} />;
};

export default Status;
