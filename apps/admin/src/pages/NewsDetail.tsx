import _ from "lodash";
import ImageUpload from "@/components/ImageUpload";
import ResourceDetail from "@/components/ResourceDetail";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { type News, news, useNewsImage } from "@/queries/news";

const NewsImage = ({ row }: { row: News }) => {
  const image = useNewsImage(row.id);
  // 失敗は通知に出るので、ここでは待つだけ
  return (
    <ImageUpload
      label="画像を選ぶ"
      url={row.image ?? undefined}
      onUpload={(file) => image.mutateAsync(file).then(_.noop, _.noop)}
      onDelete={() => image.mutate(undefined)}
    />
  );
};

export const NewsDetailPage = () => (
  <Layout title="ニュースの編集">
    <ResourceDetail resource={news} form={form.news()} outside={["image"]}>
      {(row) => <NewsImage row={row} />}
    </ResourceDetail>
  </Layout>
);

export default NewsDetailPage;
