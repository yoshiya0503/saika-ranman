import Alert from "@mui/material/Alert";
import AlertTitle from "@mui/material/AlertTitle";
import Snackbar from "@mui/material/Snackbar";
import type { Message as MessageType } from "@/stores/message";

type Props = {
  open: boolean;
  message?: MessageType;
  onCloseMessage: () => void;
};

export const Message = (props: Props) => (
  <Snackbar anchorOrigin={{ vertical: "top", horizontal: "right" }} autoHideDuration={4000} open={props.open} onClose={props.onCloseMessage}>
    <Alert variant="filled" onClose={props.onCloseMessage} severity={props.message?.status}>
      <AlertTitle sx={{ fontSize: "inherit", mb: props.message?.description ? 0.5 : 0 }}>{props.message?.title}</AlertTitle>
      {props.message?.description}
    </Alert>
  </Snackbar>
);

export default Message;
