import _ from "lodash";
import AddIcon from "@mui/icons-material/Add";
import DeleteIcon from "@mui/icons-material/DeleteOutlined";
import Button from "@mui/material/Button";
import Grid from "@mui/material/Grid";
import IconButton from "@mui/material/IconButton";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import { Controller, useFieldArray, useFormContext } from "react-hook-form";
import Field, { type FieldProps } from "@/components/Form/Field";

// 行を好きな数だけ足せる項目(詳細、リンクなど)。1 行の中身は item.items で決まる
export const ListField = (props: FieldProps) => {
  const { control } = useFormContext();
  const { fields, append, remove } = useFieldArray({ control, name: props.item.key });

  const emptyRow = _.chain(props.item.items)
    .keyBy("key")
    .mapValues((item) => item.value)
    .value();

  return (
    <Stack spacing={2}>
      <Typography variant="subtitle1" fontWeight={700}>
        {props.item.label}
      </Typography>
      {_.map(fields, (row, index) => (
        <Stack key={row.id} direction="row" spacing={1} alignItems="flex-start">
          <Grid container spacing={2} sx={{ flexGrow: 1 }}>
            {_.map(props.item.items, (item) => (
              <Grid key={item.key} size={{ xs: item.size ?? 12 }}>
                <Controller
                  name={`${props.item.key}.${index}.${item.key}`}
                  control={control}
                  rules={item.rules}
                  defaultValue={item.value}
                  render={(renderProps) => <Field item={item} {...renderProps} />}
                />
              </Grid>
            ))}
          </Grid>
          <IconButton aria-label={`${props.item.label}${index + 1}を削除`} onClick={() => remove(index)} sx={{ mt: 1 }}>
            <DeleteIcon />
          </IconButton>
        </Stack>
      ))}
      <Button sx={{ alignSelf: "flex-start" }} variant="outlined" size="small" startIcon={<AddIcon />} onClick={() => append(emptyRow)}>
        {props.item.label}を追加
      </Button>
    </Stack>
  );
};

export default ListField;
