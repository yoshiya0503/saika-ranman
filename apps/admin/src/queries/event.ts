import { createResource } from "@/queries/resource";
import type { BaseModel } from "@/types/common";

export type EventKind = "match" | "stream" | "event";

// 予定。リーグ戦の日、配信、イベントを同じ表で持つ
export interface Event extends BaseModel {
  kind: EventKind;
  title: string;
  description: string;
  starts_at: string;
  // 終わる日時。決まっていなければ null
  ends_at: string | null;
  url: string;
}

export const events = createResource<Event>({ key: "events", path: "/admin/v1/events", label: "予定" });
