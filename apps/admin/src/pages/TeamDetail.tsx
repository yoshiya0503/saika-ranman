import ResourceDetail from "@/components/ResourceDetail";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { teams } from "@/queries/oshi";

export const TeamDetailPage = () => (
  <Layout title="チームの編集">
    <ResourceDetail resource={teams} form={form.team()} />
  </Layout>
);

export default TeamDetailPage;
