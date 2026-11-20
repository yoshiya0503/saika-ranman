import Alert from "@mui/material/Alert";
import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { teams } from "@/queries/oshi";

export const TeamsPage = () => (
  <Layout title="チーム">
    <Alert severity="info" sx={{ mt: 2 }}>
      リーグの全チームと、それぞれの推しコメの文言を登録します。ほかのチームも登録しておくと、「複数のチームに書いた人は最初の 1 件だけ」を正しく数えられます。
    </Alert>
    <ResourceList resource={teams} columns={columns.teams()} createForm={form.team()} detailPath="/teams" nameOf={(row) => row.name} />
  </Layout>
);

export default TeamsPage;
