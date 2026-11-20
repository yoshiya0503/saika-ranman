import Paper from "@mui/material/Paper";
import Typography from "@mui/material/Typography";
import CenterLayout from "@/layouts/CenterLayout";

const ErrorPage = () => (
  <CenterLayout>
    <Paper sx={{ p: 4, textAlign: "center" }} variant="outlined">
      <Typography variant="h4" gutterBottom>
        404
      </Typography>
      <Typography variant="body1" color="text.secondary">
        ページが見つかりません
      </Typography>
    </Paper>
  </CenterLayout>
);

export default ErrorPage;
