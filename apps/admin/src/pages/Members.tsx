import _ from "lodash";
import { useCallback } from "react";
import { useNavigate } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import ActionButton from "@/components/ActionButton";
import Form from "@/components/Form";
import SaveDialog from "@/components/SaveDialog";
import Table from "@/components/Table";
import { form, columns } from "@/config";
import useDialog from "@/hooks/useDialog";
import Layout from "@/layouts/Layout";
import { type Member, memberQueries, useCreateMember, useDestroyMember } from "@/queries/member";

const MembersTable = () => {
  const navigate = useNavigate();
  const [isCreateOpen, openCreateDialog, closeCreateDialog] = useDialog();
  const [isDeleteOpen, openDeleteDialog, closeDeleteDialog, deleteData] = useDialog<Member>();
  const { data: members } = useSuspenseQuery(memberQueries.list());
  const createMember = useCreateMember();
  const destroyMember = useDestroyMember();

  const onCreate = useCallback(
    (data: Partial<Member>) => {
      // 新しいメンバーは、一覧のいちばん後ろに置く
      const last = _.max(_.map(members, "sort_order")) ?? 0;
      createMember.mutate({ ...data, sort_order: last + 1, hero_order: last + 1 });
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
          if (deleteData) destroyMember.mutate(deleteData.id);
        }}
      />
      <ActionButton onClick={() => openCreateDialog()} />
    </>
  );
};

export const MembersPage = () => (
  <Layout title="メンバー">
    <MembersTable />
  </Layout>
);

export default MembersPage;
