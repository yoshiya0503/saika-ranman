import axios from "axios";
import type { StateCreator } from "zustand";
import type { MessageSlice } from "@/stores/message";
import type { AdminUser } from "@/stores/adminUser";

// サーバーで使えるログイン方法
export interface AuthConfig {
  discord: boolean;
  dev_login: boolean;
}

export interface AuthenticationSlice {
  // undefined: まだ確認していない / null: ログインしていない
  me?: AdminUser | null;
  authConfig?: AuthConfig;
  getMe: () => Promise<AdminUser | null>;
  getAuthConfig: () => Promise<AuthConfig>;
  devLogin: () => Promise<void>;
  logout: () => Promise<void>;
}

export const createAuthenticationSlice: StateCreator<AuthenticationSlice & MessageSlice, [], [], AuthenticationSlice> = (set, get) => ({
  me: undefined,
  getMe: async () => {
    try {
      const response = await axios.get("/admin/v1/auth/me");
      set({ me: response.data.me });
      return response.data.me;
    } catch (e) {
      set({ me: null });
      if (!(axios.isAxiosError(e) && e.response?.status === 401)) {
        get().createFailedMessage({ status: "error", title: "ログイン状態の確認に失敗しました" }, e);
      }
      return null;
    }
  },
  getAuthConfig: async () => {
    try {
      const response = await axios.get("/admin/v1/auth/config");
      set({ authConfig: response.data });
      return response.data;
    } catch (e) {
      const fallback = { discord: false, dev_login: false };
      set({ authConfig: fallback });
      get().createFailedMessage({ status: "error", title: "ログイン方法の取得に失敗しました" }, e);
      return fallback;
    }
  },
  devLogin: async () => {
    try {
      const response = await axios.post("/admin/v1/auth/dev-login");
      set({ me: response.data.me });
      get().createMessage({ status: "success", title: "ログインに成功しました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "ログインに失敗しました" }, e);
    }
  },
  logout: async () => {
    try {
      await axios.post("/admin/v1/auth/logout");
      set({ me: null });
      get().createMessage({ status: "success", title: "ログアウトしました" });
    } catch (e) {
      get().createFailedMessage({ status: "error", title: "ログアウトに失敗しました" }, e);
    }
  },
});
