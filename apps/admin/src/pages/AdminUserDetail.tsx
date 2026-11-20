import _ from "lodash";
import SaveIcon from "@mui/icons-material/SaveRounded";
import { useParams } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import { form } from "@/config";
import Layout from "@/layouts/Layout";
import { type AdminUser, adminUserQueries, useUpdateAdminUser } from "@/queries/adminUser";

const AdminUserForm = () => {
  const id = _.toNumber(useParams().id);
  const { data: adminUser } = useSuspenseQuery(adminUserQueries.detail(id));
  const updateAdminUser = useUpdateAdminUser(id);

  return (
    <>
      <Controller items={[{ id: "adminUser", text: "保存", icon: <SaveIcon /> }]} />
      <Form
        id="adminUser"
        items={form.adminUser()}
        data={adminUser}
        onSubmit={(data: AdminUser) => updateAdminUser.mutate({ role: data.role, status: data.status })}
      />
    </>
  );
};

export const AdminUserDetailPage = () => (
  <Layout title="管理者の権限と状態">
    <AdminUserForm />
  </Layout>
);

export default AdminUserDetailPage;
