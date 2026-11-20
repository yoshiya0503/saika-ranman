import CircularProgress from "@mui/material/CircularProgress";
import Stack from "@mui/material/Stack";

export const Loading = () => (
  <Stack sx={{ height: "60vh", width: "100%" }} justifyContent="center" alignItems="center">
    <CircularProgress />
  </Stack>
);

export default Loading;
