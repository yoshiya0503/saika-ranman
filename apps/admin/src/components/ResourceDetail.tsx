import _ from "lodash";
import SaveIcon from "@mui/icons-material/SaveRounded";
import { useParams } from "react-router-dom";
import { useSuspenseQuery } from "@tanstack/react-query";
import Controller from "@/components/Controller";
import Form from "@/components/Form";
import type { FormType } from "@/config/form";
import type { Resource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

type Props<T extends BaseModel> = {
  resource: Resource<T>;
  form: FormType[];
  // フォームの外で変える項目 (画像など)。フォームに渡さないので、変えても入力途中の内容が戻らない
  outside?: (keyof T)[];
  // そのリソースだけの欄 (画像の差し替え、取り込みなど)
  children?: (row: T) => React.ReactNode;
  // children をフォームの上に置くか下に置くか。省くと上
  childrenPosition?: "above" | "below";
};

// 1 件の編集画面の共通部分: 保存ボタン + フォーム + (あれば独自の欄)
export const ResourceDetail = <T extends BaseModel>(props: Props<T>) => {
  const { resource } = props;
  const id = _.toNumber(useParams().id);
  const { data: row } = useSuspenseQuery(resource.queries.detail(id));
  const update = resource.useUpdate(id);
  const formId = `${resource.keys.all[0]}-detail`;

  return (
    <>
      <Controller items={[{ id: formId, text: "保存", icon: <SaveIcon /> }]} />
      {props.childrenPosition !== "below" && props.children?.(row)}
      <Form id={formId} items={props.form} data={_.omit(row, props.outside ?? []) as Partial<T>} onSubmit={(data: Partial<T>) => update.mutate(data)} />
      {props.childrenPosition === "below" && props.children?.(row)}
    </>
  );
};

export default ResourceDetail;
