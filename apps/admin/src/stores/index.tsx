import { create } from "zustand";
import { type AuthenticationSlice, createAuthenticationSlice } from "@/stores/authentication";
import { type MessageSlice, createMessageSlice } from "@/stores/message";
import { type AdminUserSlice, createAdminUserSlice } from "@/stores/adminUser";
import { type MemberSlice, createMemberSlice } from "@/stores/member";

type StoreSlice = AuthenticationSlice & MessageSlice & AdminUserSlice & MemberSlice;

export const useStore = create<StoreSlice>()((...a) => ({
  ...createAuthenticationSlice(...a),
  ...createMessageSlice(...a),
  ...createAdminUserSlice(...a),
  ...createMemberSlice(...a),
}));

export type MainSlice = StoreSlice;
