import axios from "axios";
import type { StateCreator } from "zustand";
import type { MessageSlice } from "@/stores/message";
import type { BaseModel } from "@/types/common";

// 「誕生日|6月7日」のような、見出しと内容の 1 行
export interface MemberDetail {
  label: string;
  value: string;
}

export type MemberLinkKind = "youtube" | "x" | "raidori" | "booth" | "other";

// 外部リンク。サイトでは種類からアイコンを決める
export interface MemberLink {
  kind: MemberLinkKind;
  // 種類が「その他」のときの表示名
  label: string;
  url: string;
}

export interface Member extends BaseModel {
  slug: string;
  name: string;
  title: string;
  profile: string;
  color: string;
  image_url: string;
  details: MemberDetail[];
  links: MemberLink[];
  sort_order: number;
  hero_order: number;
}

export interface MemberSlice {
  member?: Member | null;
  members?: Member[];
  listMembers: () => Promise<Member[]>;
  getMember: (memberId: number) => Promise<Member | null>;
  createMember: (member: Partial<Member>) => Promise<void>;
  updateMember: (memberId: number, member: Partial<Member>) => Promise<void>;
  destroyMember: (memberId: number) => Promise<void>;
  uploadMemberImage: (memberId: number, image: File) => Promise<void>;
}

export const createMemberSlice: StateCreator<MemberSlice & MessageSlice, [], [], MemberSlice> = (set, get) => ({
  listMembers: async () => {
    try {
      const response = await axios.get("/admin/v1/members");
      set({ members: response.data });
      return response.data;
    } catch (e) {
      set({ members: [] });
      get().createFailedMessage({ status: "error", title: "メンバー一覧の取得に失敗しました" }, e);
      return [];
    }
  },
  getMember: async (memberId) => {
    try {
      const response = await axios.get(`/admin/v1/members/${memberId}`);
      set({ member: response.data });
      return response.data;
    } catch (e) {
      set({ member: null });
      get().createFailedMessage({ status: "error", title: "メンバーの取得に失敗しました" }, e);
      return null;
    }
  },
  createMember: async (member) => {
    try {
      await axios.post("/admin/v1/members", member);
      await get().listMembers();
      get().createMessage({ status: "success", title: "メンバーを追加しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "メンバーの追加に失敗しました" }, e);
    }
  },
  updateMember: async (memberId, member) => {
    try {
      const response = await axios.put(`/admin/v1/members/${memberId}`, member);
      set({ member: response.data });
      await get().listMembers();
      get().createMessage({ status: "success", title: "メンバーを保存しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "メンバーの保存に失敗しました" }, e);
    }
  },
  destroyMember: async (memberId) => {
    try {
      await axios.delete(`/admin/v1/members/${memberId}`);
      await get().listMembers();
      get().createMessage({ status: "success", title: "メンバーを削除しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "メンバーの削除に失敗しました" }, e);
    }
  },
  uploadMemberImage: async (memberId, image) => {
    try {
      const data = new FormData();
      data.append("image", image);
      const response = await axios.post(`/admin/v1/members/${memberId}/image`, data);
      // フォームの入力途中の内容を消さないよう、立ち絵の URL だけ差し替える
      const current = get().member;
      if (current?.id === memberId) {
        set({ member: { ...current, image_url: response.data.image_url } });
      }
      await get().listMembers();
      get().createMessage({ status: "success", title: "立ち絵を差し替えました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "立ち絵のアップロードに失敗しました" }, e);
    }
  },
});
