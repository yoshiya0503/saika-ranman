import ResourceDetail from "@/components/ResourceDetail";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { events } from "@/queries/event";

export const EventDetailPage = () => (
  <Layout title="予定の編集">
    <ResourceDetail resource={events} form={form.event()} />
  </Layout>
);

export default EventDetailPage;
