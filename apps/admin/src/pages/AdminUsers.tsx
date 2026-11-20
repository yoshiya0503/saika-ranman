import { useCallback } from "react";
import { useNavigate } from "react-router-dom";
import Alert from "@mui/material/Alert";
import { useSuspenseQuery } from "@tanstack/react-query";
import SaveDialog from "@/components/SaveDialog";
import Table from "@/components/Table";
import { columns } from "@/config";
import useDialog from "@/hooks/useDialog";
import Layout from "@/layouts/Layout";
import { type AdminUser, adminUserQueries, useDestroyAdminUser } from "@/queries/adminUser";

const AdminUsersTable = () => {
  const navigate = useNavigate();
  const [isDeleteOpen, openDeleteDialog, closeDeleteDialog, deleteData] = useDialog<AdminUser>();
  const { data: adminUsers } = useSuspenseQuery(adminUserQueries.list());
  const destroyAdminUser = useDestroyAdminUser();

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
          if (deleteData) destroyAdminUser.mutate(deleteData.id);
        }}
      />
    </>
  );
};

export const AdminUsersPage = () => (
  <Layout title="管理者">
    <AdminUsersTable />
  </Layout>
);

export default AdminUsersPage;
