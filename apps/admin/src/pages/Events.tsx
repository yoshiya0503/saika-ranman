import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { events } from "@/queries/event";

export const EventsPage = () => (
  <Layout title="予定">
    <ResourceList
      resource={events}
      columns={columns.events()}
      createForm={form.events()}
      createDescription="リーグ戦の日、配信、イベントを登録します。サイトのスケジュールとイベントに出ます。"
      detailPath="/events"
      nameOf={(row) => row.title}
    />
  </Layout>
);

export default EventsPage;
