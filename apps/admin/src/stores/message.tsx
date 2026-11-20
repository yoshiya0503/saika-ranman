import _ from "lodash";
import axios from "axios";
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
  // サーバーはエラーの理由を { detail: "..." } で返すので、それを説明として出す
  createFailedMessage: (message, e) => {
    if (!axios.isAxiosError(e)) {
      set({ message: { title: "予期しないエラー", status: "error" }, isOpenMessage: true });
      return;
    }
    if (!e.response) {
      set({ message: { title: "サーバーに接続できません", status: "error" }, isOpenMessage: true });
      return;
    }
    const detail = e.response.data?.detail;
    const description = _.isString(detail) ? detail : e.response.statusText;
    set({ message: { title: message.title, description, status: "error" }, isOpenMessage: true });
  },
});

export default createMessageSlice;
