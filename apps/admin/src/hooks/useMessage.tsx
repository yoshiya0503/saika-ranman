import { useStore } from "@/stores";

// 画面の右上に出す通知。保存の成功や失敗を知らせるのに使う
export const useMessage = () => {
  const createMessage = useStore((state) => state.createMessage);
  const createFailedMessage = useStore((state) => state.createFailedMessage);
  return { createMessage, createFailedMessage };
};

export default useMessage;
