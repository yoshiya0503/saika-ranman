import Fab from "@mui/material/Fab";
import AddIcon from "@mui/icons-material/Add";

type Props = {
  onClick: () => void;
};

// 画面の右下に浮かぶ「追加」ボタン
export const ActionButton = (props: Props) => (
  <Fab sx={{ position: "fixed", bottom: 32, right: 48 }} color="primary" aria-label="追加" onClick={props.onClick}>
    <AddIcon />
  </Fab>
);

export default ActionButton;
