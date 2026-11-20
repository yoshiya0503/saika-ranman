import _ from "lodash";
import SaveIcon from "@mui/icons-material/SaveRounded";
import { Suspense, useCallback } from "react";
import { useParams } from "react-router-dom";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import Loading from "@/components/Loading";
import { form } from "@/config";
import useLoad from "@/hooks/useLoad";
import Layout from "@/layouts/Layout";
import { useStore } from "@/stores";
import type { AdminUser } from "@/stores/adminUser";

const AdminUserForm = () => {
  const id = _.toNumber(useParams().id);
  const getAdminUser = useStore((state) => state.getAdminUser);

  useLoad(`adminUser:${id}`, () => getAdminUser(id));
  const adminUser = useStore((state) => state.adminUser);
  const updateAdminUser = useStore((state) => state.updateAdminUser);

  const onUpdate = useCallback(
    (data: AdminUser) => {
      updateAdminUser(id, { role: data.role, status: data.status });
    },
    [id, updateAdminUser],
  );

  // 取得に失敗したとき(理由は通知に出ている)
  if (!adminUser) return null;

  return (
    <>
      <Controller items={[{ id: "adminUser", text: "保存", icon: <SaveIcon /> }]} />
      <Form id="adminUser" items={form.adminUser()} data={adminUser} onSubmit={onUpdate} />
    </>
  );
};

export const AdminUserDetailPage = () => (
  <Layout title="管理者の権限と状態">
    <Suspense fallback={<Loading />}>
      <AdminUserForm />
    </Suspense>
  </Layout>
);

export default AdminUserDetailPage;
