import axios from "axios";
import type { StateCreator } from "zustand";
import type { MessageSlice } from "@/stores/message";
import type { BaseModel, AdminRole, AdminStatus } from "@/types/common";

// 管理画面に入れる人。Discord でログインすると「承認待ち」で登録される
export interface AdminUser extends BaseModel {
  discord_id: string;
  name: string;
  avatar_url: string;
  role: AdminRole;
  status: AdminStatus;
  login_at?: string;
}

export interface AdminUserSlice {
  adminUser?: AdminUser | null;
  adminUsers?: AdminUser[];
  listAdminUsers: () => Promise<AdminUser[]>;
  getAdminUser: (adminUserId: number) => Promise<AdminUser | null>;
  updateAdminUser: (adminUserId: number, adminUser: Pick<AdminUser, "role" | "status">) => Promise<void>;
  destroyAdminUser: (adminUserId: number) => Promise<void>;
}

export const createAdminUserSlice: StateCreator<AdminUserSlice & MessageSlice, [], [], AdminUserSlice> = (set, get) => ({
  listAdminUsers: async () => {
    try {
      const response = await axios.get("/admin/v1/admin-users");
      set({ adminUsers: response.data });
      return response.data;
    } catch (e) {
      set({ adminUsers: [] });
      get().createFailedMessage({ status: "error", title: "管理者一覧の取得に失敗しました" }, e);
      return [];
    }
  },
  getAdminUser: async (adminUserId) => {
    try {
      const response = await axios.get(`/admin/v1/admin-users/${adminUserId}`);
      set({ adminUser: response.data });
      return response.data;
    } catch (e) {
      set({ adminUser: null });
      get().createFailedMessage({ status: "error", title: "管理者の取得に失敗しました" }, e);
      return null;
    }
  },
  updateAdminUser: async (adminUserId, adminUser) => {
    try {
      const response = await axios.put(`/admin/v1/admin-users/${adminUserId}`, adminUser);
      set({ adminUser: response.data });
      await get().listAdminUsers();
      get().createMessage({ status: "success", title: "管理者を更新しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "管理者の更新に失敗しました" }, e);
    }
  },
  destroyAdminUser: async (adminUserId) => {
    try {
      await axios.delete(`/admin/v1/admin-users/${adminUserId}`);
      await get().listAdminUsers();
      get().createMessage({ status: "success", title: "管理者を削除しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "管理者の削除に失敗しました" }, e);
    }
  },
});
