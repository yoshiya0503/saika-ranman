import Box from "@mui/material/Box";

type Props = {
  url?: string;
};

// 一覧の行に出す小さな画像
export const Thumbnail = (props: Props) => {
  if (!props.url) return null;
  return (
    <Box sx={{ display: "flex", alignItems: "center", height: "100%" }}>
      <Box component="img" src={props.url} alt="" sx={{ height: 44, width: 44, objectFit: "contain" }} />
    </Box>
  );
};

export default Thumbnail;
