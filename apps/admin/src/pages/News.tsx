import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { news } from "@/queries/news";

export const NewsPage = () => (
  <Layout title="ニュース">
    <ResourceList
      resource={news}
      columns={columns.news()}
      createForm={form.newsCreate()}
      createDescription="追加した時点では下書きです。本文、公開日時、画像は、追加したあとの編集画面で入れます。"
      detailPath="/news"
      nameOf={(row) => row.title}
    />
  </Layout>
);

export default NewsPage;
