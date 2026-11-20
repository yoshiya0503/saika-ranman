import Typography from "@mui/material/Typography";
import Stack from "@mui/material/Stack";

export const Logo = () => (
  <Stack spacing={0.5}>
    <Typography variant="h5" sx={{ fontFamily: '"Hiragino Mincho ProN", "Yu Mincho", serif', fontWeight: 700, letterSpacing: "0.2em" }}>
      彩華爛漫
    </Typography>
    <Typography variant="caption" sx={{ letterSpacing: "0.3em", opacity: 0.8 }}>
      ADMIN
    </Typography>
  </Stack>
);

export default Logo;
