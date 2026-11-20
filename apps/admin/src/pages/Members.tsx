import _ from "lodash";
import { Suspense, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import ActionButton from "@/components/ActionButton";
import Form from "@/components/Form";
import Loading from "@/components/Loading";
import SaveDialog from "@/components/SaveDialog";
import Table from "@/components/Table";
import { form, columns } from "@/config";
import useDialog from "@/hooks/useDialog";
import useLoad from "@/hooks/useLoad";
import Layout from "@/layouts/Layout";
import { useStore } from "@/stores";
import type { Member } from "@/stores/member";

const MembersTable = () => {
  const navigate = useNavigate();
  const [isCreateOpen, openCreateDialog, closeCreateDialog] = useDialog();
  const [isDeleteOpen, openDeleteDialog, closeDeleteDialog, deleteData] = useDialog<Member>();
  const listMembers = useStore((state) => state.listMembers);

  useLoad("members", listMembers);
  const members = useStore((state) => state.members) ?? [];
  const createMember = useStore((state) => state.createMember);
  const destroyMember = useStore((state) => state.destroyMember);

  const onCreate = useCallback(
    (data: Partial<Member>) => {
      // 新しいメンバーは、一覧のいちばん後ろに置く
      const last = _.max(_.map(members, "sort_order")) ?? 0;
      createMember({ ...data, sort_order: last + 1, hero_order: last + 1 });
      closeCreateDialog();
    },
    [createMember, closeCreateDialog, members],
  );

  const onDetail = useCallback(
    (data?: Member) => {
      if (data) navigate(`/members/${data.id}`);
    },
    [navigate],
  );

  const actions = [
    { label: "編集", onClick: onDetail },
    { label: "削除", onClick: openDeleteDialog },
  ];

  return (
    <>
      <Table columns={columns.members()} rows={members} actions={actions} onDetail={onDetail} />
      <SaveDialog id="members" title="メンバーの追加" description="自己紹介や立ち絵は、追加したあとの編集画面で入れます。" open={isCreateOpen} onClose={closeCreateDialog}>
        {isCreateOpen && <Form id="members" items={form.members()} onSubmit={onCreate} />}
      </SaveDialog>
      <SaveDialog
        title="メンバーの削除"
        description={`「${deleteData?.name ?? ""}」を削除します。立ち絵も一緒に消え、元に戻せません。`}
        open={isDeleteOpen}
        onClose={closeDeleteDialog}
        onDelete={() => {
          if (deleteData) destroyMember(deleteData.id);
        }}
      />
      <ActionButton onClick={() => openCreateDialog()} />
    </>
  );
};

export const MembersPage = () => (
  <Layout title="メンバー">
    <Suspense fallback={<Loading />}>
      <MembersTable />
    </Suspense>
  </Layout>
);

export default MembersPage;
