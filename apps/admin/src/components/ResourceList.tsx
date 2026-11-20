import type { GridColDef } from "@mui/x-data-grid";
import { useNavigate } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import ActionButton from "@/components/ActionButton";
import Form from "@/components/Form";
import SaveDialog from "@/components/SaveDialog";
import Table from "@/components/Table";
import type { FormType } from "@/config/form";
import useDialog from "@/hooks/useDialog";
import type { Resource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

type Props<T extends BaseModel> = {
  resource: Resource<T>;
  columns: GridColDef<T>[];
  // 追加ダイアログの項目。省くと追加ボタンを出さない
  createForm?: FormType[];
  // 追加ダイアログに添える説明
  createDescription?: string;
  // 編集画面の URL (行の ID が後ろに付く)。省くと行から編集画面へ行けない
  detailPath?: string;
  // 削除の確認に出す、その行の呼び名
  nameOf: (row: T) => string;
  // 一覧を絞る条件 (API のクエリ)
  params?: Record<string, string | number | undefined>;
};

// 一覧 + 追加ダイアログ + 削除の確認。追加・更新・削除がそろったリソース (queries/resource.ts) の一覧画面の共通部分
export const ResourceList = <T extends BaseModel>(props: Props<T>) => {
  const { resource } = props;
  const navigate = useNavigate();
  const [isCreateOpen, openCreateDialog, closeCreateDialog] = useDialog();
  const [isDeleteOpen, openDeleteDialog, closeDeleteDialog, deleteData] = useDialog<T>();
  const { data: rows } = useSuspenseQuery(resource.queries.list(props.params));
  const create = resource.useCreate();
  const destroy = resource.useDestroy();

  const onDetail = (row?: T) => {
    if (row && props.detailPath) navigate(`${props.detailPath}/${row.id}`);
  };
  const actions = [...(props.detailPath ? [{ label: "編集", onClick: onDetail }] : []), { label: "削除", onClick: openDeleteDialog }];

  return (
    <>
      <Table columns={props.columns} rows={rows} actions={actions} onDetail={onDetail} />
      {props.createForm && (
        <>
          <SaveDialog id={resource.keys.all[0]} title={`${resource.label}の追加`} description={props.createDescription} open={isCreateOpen} onClose={closeCreateDialog}>
            {isCreateOpen && (
              <Form
                id={resource.keys.all[0]}
                items={props.createForm}
                onSubmit={(data: Partial<T>) => {
                  create.mutate(data);
                  closeCreateDialog();
                }}
              />
            )}
          </SaveDialog>
          <ActionButton onClick={() => openCreateDialog()} />
        </>
      )}
      <SaveDialog
        title={`${resource.label}の削除`}
        description={`「${deleteData ? props.nameOf(deleteData) : ""}」を削除します。元に戻せません。`}
        open={isDeleteOpen}
        onClose={closeDeleteDialog}
        onDelete={() => {
          if (deleteData) destroy.mutate(deleteData.id);
        }}
      />
    </>
  );
};

export default ResourceList;
