import _ from "lodash";
import FormControlLabel from "@mui/material/FormControlLabel";
import MenuItem from "@mui/material/MenuItem";
import Switch from "@mui/material/Switch";
import TextField from "@mui/material/TextField";
import { format, isValid, parseISO } from "date-fns";
import type { ControllerFieldState, ControllerRenderProps, FieldValues } from "react-hook-form";
import ListField from "@/components/Form/List";
import type { FormType } from "@/config/form";

export type FieldProps = {
  item: FormType;
  field: ControllerRenderProps<FieldValues>;
  fieldState: ControllerFieldState;
};

// ISO 形式の日時を、datetime-local の入力欄の形 (この端末の時刻の 2027-01-10T20:00) にする
const toLocalInput = (value: unknown) => {
  if (!_.isString(value) || !value) return "";
  const date = parseISO(value);
  return isValid(date) ? format(date, "yyyy-MM-dd'T'HH:mm") : "";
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
    case "switch":
      return (
        <FormControlLabel
          control={<Switch checked={!!field.value} onChange={(e) => field.onChange(e.target.checked)} onBlur={field.onBlur} />}
          label={item.label}
          disabled={item.disabled}
        />
      );
    case "datetime":
      // 値は API と同じ ISO 形式 (未入力は null) で持ち、入力欄にはこの端末の時刻で出す
      return (
        <TextField
          {...common}
          type="datetime-local"
          value={toLocalInput(field.value)}
          onChange={(e) => field.onChange(e.target.value ? new Date(e.target.value).toISOString() : null)}
          slotProps={{ inputLabel: { shrink: true } }}
        />
      );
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
