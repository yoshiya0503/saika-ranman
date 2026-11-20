import Stack from "@mui/material/Stack";
import Message from "@/components/Message";
import { useStore } from "@/stores";

type Props = {
  children: React.ReactNode;
};

// 画面の中央に 1 つだけ置くレイアウト(ログイン画面など)
export const CenterLayout = (props: Props) => {
  const message = useStore((state) => state.message);
  const removeMessage = useStore((state) => state.removeMessage);
  const isOpenMessage = useStore((state) => state.isOpenMessage);
  return (
    <Stack sx={{ minHeight: "100vh" }} component="main" justifyContent="center" alignItems="center">
      {props.children}
      <Message open={isOpenMessage} message={message} onCloseMessage={removeMessage} />
    </Stack>
  );
};

export default CenterLayout;
