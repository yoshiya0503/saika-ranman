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
};

export const Status = (props: Props) => {
  const status = labels[props.type ?? ""];
  if (!status) return null;
  return <Chip variant="outlined" size="small" color={status.color} label={status.label} />;
};

export default Status;
