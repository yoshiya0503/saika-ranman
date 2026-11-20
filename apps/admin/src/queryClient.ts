import axios from "axios";
import { QueryClient } from "@tanstack/react-query";

// サーバーから取ったデータの置き場所。取得、キャッシュ、取り直しをまとめて受け持つ
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // 「見つからない」「権限がない」は何度試しても同じなので、通信の失敗などだけ 1 回やり直す
      retry: (failureCount, error) => {
        const status = axios.isAxiosError(error) ? error.response?.status : undefined;
        return (!status || status >= 500) && failureCount < 1;
      },
    },
  },
});

export default queryClient;
