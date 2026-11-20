import _ from "lodash";
import type { GridColDef, GridValidRowModel } from "@mui/x-data-grid";
import { DataGrid, GridActionsCellItem } from "@mui/x-data-grid";
import { format, parseISO, isValid } from "date-fns";
import Thumbnail from "@/components/Thumbnail";
import Status from "@/components/Status";

type Props<T extends GridValidRowModel> = {
  columns: GridColDef<T>[];
  rows: T[];
  // 行の右端のメニューに出す操作
  actions?: {
    label: string;
    onClick: (data?: T) => void;
  }[];
  // 行をダブルクリックしたとき
  onDetail?: (data?: T) => void;
};

const formatDateTime = (value?: string) => {
  if (!value) return "";
  const date = parseISO(value);
  return isValid(date) ? format(date, "yyyy/MM/dd HH:mm") : "";
};

export const Table = <T extends GridValidRowModel>(props: Props<T>) => {
  // 列の名前から、よくある見せ方を決める(個別に renderCell があればそちらを使う)
  const columns = _.map(props.columns, (column): GridColDef<T> => {
    if (column.renderCell) return column;
    if (column.field === "image" || _.endsWith(column.field, "_image")) {
      return { ...column, renderCell: (params) => <Thumbnail url={params.value as string} /> };
    }
    if (column.field === "status") {
      return { ...column, renderCell: (params) => <Status type={params.value as string} /> };
    }
    if (_.endsWith(column.field, "_at")) {
      return { ...column, valueFormatter: formatDateTime };
    }
    return column;
  });

  const actions: GridColDef<T> = {
    field: "actions",
    type: "actions",
    width: 56,
    getActions: (params) =>
      _.map(props.actions, (action) => <GridActionsCellItem showInMenu label={action.label} onClick={() => action.onClick(params.row)} />),
  };

  return (
    <DataGrid
      sx={{ my: 2, bgcolor: "background.paper" }}
      rows={props.rows}
      columns={_.isEmpty(props.actions) ? columns : _.concat(columns, actions)}
      onRowDoubleClick={(params) => props.onDetail?.(params.row)}
      pageSizeOptions={[25, 50, 100]}
      initialState={{ pagination: { paginationModel: { page: 0, pageSize: 50 } } }}
      disableRowSelectionOnClick
      autoHeight
    />
  );
};

export default Table;
