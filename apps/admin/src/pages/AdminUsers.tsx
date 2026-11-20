import _ from "lodash";
import { Suspense, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import Alert from "@mui/material/Alert";
import Loading from "@/components/Loading";
import SaveDialog from "@/components/SaveDialog";
import Table from "@/components/Table";
import { columns } from "@/config";
import useDialog from "@/hooks/useDialog";
import useLoad from "@/hooks/useLoad";
import Layout from "@/layouts/Layout";
import { useStore } from "@/stores";
import type { AdminUser } from "@/stores/adminUser";

const AdminUsersTable = () => {
  const navigate = useNavigate();
  const [isDeleteOpen, openDeleteDialog, closeDeleteDialog, deleteData] = useDialog<AdminUser>();
  const listAdminUsers = useStore((state) => state.listAdminUsers);

  useLoad("adminUsers", listAdminUsers);
  const adminUsers = useStore((state) => state.adminUsers) ?? [];
  const destroyAdminUser = useStore((state) => state.destroyAdminUser);

  const onDetail = useCallback(
    (data?: AdminUser) => {
      if (data) navigate(`/admin-users/${data.id}`);
    },
    [navigate],
  );

  const actions = [
    { label: "権限と状態の変更", onClick: onDetail },
    { label: "削除", onClick: openDeleteDialog },
  ];

  return (
    <>
      <Alert severity="info" sx={{ mt: 2 }}>
        管理者はここからは追加しません。入れたい人に管理画面を開いて Discord でログインしてもらうと「承認待ち」で並ぶので、状態を「有効」に変えてください。
      </Alert>
      <Table columns={columns.adminUsers()} rows={adminUsers} actions={actions} onDetail={onDetail} />
      <SaveDialog
        title="管理者の削除"
        description={`「${deleteData?.name ?? ""}」を削除します。もう一度ログインされると、また「承認待ち」で並びます。`}
        open={isDeleteOpen}
        onClose={closeDeleteDialog}
        onDelete={() => {
          if (deleteData) destroyAdminUser(deleteData.id);
        }}
      />
    </>
  );
};

export const AdminUsersPage = () => (
  <Layout title="管理者">
    <Suspense fallback={<Loading />}>
      <AdminUsersTable />
    </Suspense>
  </Layout>
);

export default AdminUsersPage;
