import Alert from "@mui/material/Alert";
import ResourceList from "@/components/ResourceList";
import { columns } from "@/config";
import Layout from "@/layouts/Layout";
import { oshiComments } from "@/queries/oshi";

export const OshiCommentsPage = () => (
  <Layout title="推しコメ">
    <Alert severity="info" sx={{ mt: 2 }}>
      取り込みで有効になった推しコメの一覧です(全チーム分)。足すときは「節」の編集画面でチャットの CSV を取り込みます。間違って入ったものは、ここから削除できます。
    </Alert>
    <ResourceList resource={oshiComments} columns={columns.oshiComments()} nameOf={(row) => `${row.author_name} の推しコメ`} />
  </Layout>
);

export default OshiCommentsPage;
