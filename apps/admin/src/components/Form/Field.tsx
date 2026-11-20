import _ from "lodash";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import type { ControllerFieldState, ControllerRenderProps, FieldValues } from "react-hook-form";
import ListField from "@/components/Form/List";
import type { FormType } from "@/config/form";

export type FieldProps = {
  item: FormType;
  field: ControllerRenderProps<FieldValues>;
  fieldState: ControllerFieldState;
};

// 項目の type に合った入力欄を出す
export const Field = (props: FieldProps) => {
  const { item, field, fieldState } = props;
  if (item.type === "list") return <ListField {...props} />;

  const common = {
    ...field,
    value: field.value ?? item.value ?? "",
    label: item.label,
    required: !!item.rules?.required,
    disabled: item.disabled || item.type === "id",
    error: fieldState.invalid,
    helperText: fieldState.error?.message || item.helperText,
    fullWidth: true,
  };

  switch (item.type) {
    case "number":
      return <TextField {...common} type="number" onChange={(e) => field.onChange(e.target.value === "" ? 0 : _.toNumber(e.target.value))} />;
    case "multiline":
      return <TextField {...common} multiline minRows={item.rows ?? 3} />;
    case "select":
      return (
        <TextField {...common} select>
          {_.map(item.options, (option) => (
            <MenuItem key={option.value} value={option.value}>
              {option.label}
            </MenuItem>
          ))}
        </TextField>
      );
    default:
      return <TextField {...common} />;
  }
};

export default Field;
