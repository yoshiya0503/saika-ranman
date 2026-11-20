import { describeError } from "@/utils/error";
import type { StateCreator } from "zustand";

export interface Message {
  title: string;
  description?: string;
  status?: "success" | "error" | "warning" | "info";
}

export interface MessageSlice {
  message?: Message;
  isOpenMessage: boolean;
  createMessage: (message: Message) => void;
  removeMessage: () => void;
  createFailedMessage: (message: Message, e: unknown) => void;
}

export const createMessageSlice: StateCreator<MessageSlice, [], [], MessageSlice> = (set) => ({
  isOpenMessage: false,
  createMessage: (message) => {
    set({ message, isOpenMessage: true });
  },
  removeMessage: () => {
    set({ isOpenMessage: false });
  },
  // 失敗の理由 (サーバーの返したエラー) を説明として添える
  createFailedMessage: (message, e) => {
    set({ message: { title: message.title, description: describeError(e), status: "error" }, isOpenMessage: true });
  },
});

export default createMessageSlice;
