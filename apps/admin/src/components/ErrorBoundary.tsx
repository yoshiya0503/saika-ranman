import _ from "lodash";
import axios from "axios";
import { Component } from "react";
import Alert from "@mui/material/Alert";
import AlertTitle from "@mui/material/AlertTitle";
import Button from "@mui/material/Button";

type Props = {
  // 「もう一度試す」を押したとき。失敗した取得をやり直せる状態に戻す
  onReset?: () => void;
  children: React.ReactNode;
};

type State = {
  error?: unknown;
};

// サーバーはエラーの理由を { detail: "..." } で返す
const describe = (error: unknown) => {
  if (!axios.isAxiosError(error)) return "予期しないエラーが起きました";
  if (!error.response) return "サーバーに接続できません";
  const detail = error.response.data?.detail;
  return _.isString(detail) ? detail : error.response.statusText;
};

// 中の取得が失敗したときに、画面を真っ白にせず理由を出す
export class ErrorBoundary extends Component<Props, State> {
  state: State = {};

  static getDerivedStateFromError(error: unknown): State {
    return { error };
  }

  reset = () => {
    this.props.onReset?.();
    this.setState({ error: undefined });
  };

  render() {
    if (_.isUndefined(this.state.error)) return this.props.children;
    return (
      <Alert
        severity="error"
        sx={{ mt: 2 }}
        action={
          <Button color="inherit" size="small" onClick={this.reset}>
            もう一度試す
          </Button>
        }
      >
        <AlertTitle>読み込みに失敗しました</AlertTitle>
        {describe(this.state.error)}
      </Alert>
    );
  }
}

export default ErrorBoundary;
