export interface BaseModel {
  id: number;
  created_at: string;
  updated_at: string;
}

export type AdminRole = "owner" | "editor";
export type AdminStatus = "pending" | "active" | "suspended";
