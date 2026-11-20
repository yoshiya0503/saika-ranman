import { create } from "zustand";
import { type MessageSlice, createMessageSlice } from "@/stores/message";

// サーバーのデータは queries/ (TanStack Query)が持つ。ここに置くのは画面だけの状態
export const useStore = create<MessageSlice>()((...a) => ({
  ...createMessageSlice(...a),
}));

export type MainSlice = MessageSlice;
