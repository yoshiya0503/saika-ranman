import SyncIcon from "@mui/icons-material/SyncRounded";
import Alert from "@mui/material/Alert";
import { useSuspenseQuery } from "@tanstack/react-query";
import Controller from "@/components/Controller";
import Table from "@/components/Table";
import { columns } from "@/config";
import Layout from "@/layouts/Layout";
import { streams, useSyncStreams } from "@/queries/stream";

const StreamsTable = () => {
  const { data: rows } = useSuspenseQuery(streams.queries.list());
  const sync = useSyncStreams();

  return (
    <>
      <Alert severity="info" sx={{ mt: 2 }}>
        サイトの「配信ポータル」に出る内容です。メンバーのリンクに入っている YouTube のチャンネルから、サーバーが数分おきに自動で取っています。ここからは編集できません(YouTube
        側で変えると、次の取得で反映されます)。メンバーに YouTube のリンクを足した直後などは、「今すぐ更新」で取り直せます。
      </Alert>
      <Controller items={[{ text: sync.isPending ? "取得中…" : "今すぐ更新", icon: <SyncIcon />, onClick: () => sync.mutate() }]} />
      <Table columns={columns.streams()} rows={rows} />
    </>
  );
};

export const StreamsPage = () => (
  <Layout title="配信">
    <StreamsTable />
  </Layout>
);

export default StreamsPage;
