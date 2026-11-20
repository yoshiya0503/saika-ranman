import _ from "lodash";
import Grid from "@mui/material/Grid";
import type { FieldValues } from "react-hook-form";
import { Controller, FormProvider, useForm } from "react-hook-form";
import Field from "@/components/Form/Field";
import type { FormType } from "@/config/form";

type Props<T> = {
  // 送信ボタンは form 属性でこの id を指す(フォームの外に置ける)
  id: string;
  items: FormType[];
  // 編集するデータ。新しく作るときは省く
  data?: Partial<T> | null;
  onSubmit: (data: T) => void;
};

// config/form.tsx の定義どおりに項目を並べたフォーム
export const Form = <T extends object>(props: Props<T>) => {
  const methods = useForm<FieldValues>({
    mode: "onTouched",
    values: (props.data ?? undefined) as FieldValues | undefined,
  });

  return (
    <FormProvider {...methods}>
      <Grid container id={props.id} component="form" spacing={3} noValidate onSubmit={methods.handleSubmit((data) => props.onSubmit(data as T))}>
        {_.map(props.items, (item) => (
          <Grid key={item.key} size={{ xs: item.size ?? 12 }}>
            <Controller
              name={item.key}
              control={methods.control}
              rules={item.rules}
              defaultValue={item.value}
              render={(renderProps) => <Field item={item} {...renderProps} />}
            />
          </Grid>
        ))}
      </Grid>
    </FormProvider>
  );
};

export default Form;
