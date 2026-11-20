import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { rounds } from "@/queries/oshi";

export const RoundsPage = () => (
  <Layout title="節">
    <ResourceList
      resource={rounds}
      columns={columns.rounds()}
      createForm={form.round()}
      createDescription="リーグ戦の節を登録します。チャットの取り込みは、追加したあとの編集画面から行います。"
      detailPath="/rounds"
      nameOf={(row) => `シーズン${row.season} 第${row.number}節`}
    />
  </Layout>
);

export default RoundsPage;
