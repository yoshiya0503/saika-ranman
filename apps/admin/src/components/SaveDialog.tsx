import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogContentText from "@mui/material/DialogContentText";
import DialogTitle from "@mui/material/DialogTitle";

type Props = {
  // 中に置いたフォームの id。指定すると「保存」がそのフォームを送信する
  id?: string;
  title: string;
  description?: string;
  open: boolean;
  onClose: () => void;
  // 指定すると「削除」ボタンを出す
  onDelete?: () => void;
  children?: React.ReactNode;
};

export const SaveDialog = (props: Props) => {
  const onDelete = () => {
    props.onDelete?.();
    props.onClose();
  };
  return (
    <Dialog maxWidth="sm" fullWidth open={props.open} onClose={props.onClose}>
      <DialogTitle>{props.title}</DialogTitle>
      <DialogContent>
        {props.description && <DialogContentText sx={{ mb: props.children ? 3 : 0 }}>{props.description}</DialogContentText>}
        {props.children}
      </DialogContent>
      <DialogActions>
        <Button onClick={props.onClose} color="inherit">
          キャンセル
        </Button>
        {props.id && (
          <Button form={props.id} type="submit" color="primary" variant="contained">
            保存
          </Button>
        )}
        {props.onDelete && (
          <Button onClick={onDelete} color="error" variant="contained">
            削除
          </Button>
        )}
      </DialogActions>
    </Dialog>
  );
};

export default SaveDialog;
