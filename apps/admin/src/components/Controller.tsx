import _ from "lodash";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import ButtonGroup from "@mui/material/ButtonGroup";

type ControllerItem = {
  // フォームの id。指定すると、そのフォームを送信するボタンになる
  id?: string;
  icon: React.ReactNode;
  text: string;
  onClick?: () => void;
};

type Props = {
  items: ControllerItem[];
};

// 詳細画面の上に並べる操作ボタン
export const Controller = (props: Props) => (
  <Box sx={{ py: 2 }}>
    <ButtonGroup variant="outlined">
      {_.map(props.items, (item, key) =>
        item.onClick ? (
          <Button key={key} startIcon={item.icon} onClick={item.onClick}>
            {item.text}
          </Button>
        ) : (
          <Button key={key} form={item.id} startIcon={item.icon} type="submit">
            {item.text}
          </Button>
        ),
      )}
    </ButtonGroup>
  </Box>
);

export default Controller;
