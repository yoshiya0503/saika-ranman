import type { RegisterOptions } from "react-hook-form";

export type FormType = {
  key: string;
  label: string;
  type: "id" | "text" | "multiline" | "number" | "select" | "switch" | "datetime" | "list";
  // 新しく作るときの初期値
  value: unknown;
  rules?: RegisterOptions;
  options?: { label: string; value: string | number }[];
  helperText?: string;
  disabled?: boolean;
  // 12 分割のうち何列ぶん使うか
  size?: number;
  rows?: number;
  // type が list のときの、1 行ぶんの項目
  items?: FormType[];
};

const required = { required: "入力してください" };

const slug: FormType = {
  key: "slug",
  label: "URL用の名前",
  value: "",
  type: "text",
  rules: { ...required, pattern: { value: /^[a-z0-9]+(-[a-z0-9]+)*$/, message: "半角の英小文字、数字、ハイフンで入力してください" } },
  helperText: "ページのURLになります(/members/この名前/)",
  size: 6,
};

const eventKinds = [
  { label: "リーグ戦", value: "match" },
  { label: "配信", value: "stream" },
  { label: "イベント", value: "event" },
];

export const form = {
  // メンバーの追加(残りの項目は、追加したあと詳細画面で入れる)
  members: (): FormType[] => [
    { key: "name", label: "名前", value: "", type: "text", rules: required, size: 6 },
    slug,
    { key: "title", label: "二つ名", value: "", type: "text", size: 6 },
  ],
  member: (): FormType[] => [
    { key: "id", label: "ID", value: 0, type: "id", disabled: true, size: 2 },
    { key: "name", label: "名前", value: "", type: "text", rules: required, size: 5 },
    { key: "title", label: "二つ名", value: "", type: "text", size: 5 },
    slug,
    {
      key: "color",
      label: "メンバーカラー",
      value: "",
      type: "text",
      rules: { pattern: { value: /^#[0-9a-fA-F]{6}$/, message: "#E72323 の形で入力してください" } },
      helperText: "例: #E72323",
      size: 2,
    },
    { key: "sort_order", label: "一覧での並び順", value: 0, type: "number", helperText: "小さいほうが先", size: 2 },
    { key: "hero_order", label: "トップでの並び順", value: 0, type: "number", helperText: "小さいほうが左", size: 2 },
    { key: "profile", label: "自己紹介", value: "", type: "multiline", rows: 5, size: 12 },
    {
      key: "details",
      label: "詳細",
      value: [],
      type: "list",
      size: 12,
      items: [
        { key: "label", label: "見出し(例: 誕生日)", value: "", type: "text", size: 4 },
        { key: "value", label: "内容(例: 6月7日)", value: "", type: "text", size: 8 },
      ],
    },
    {
      key: "links",
      label: "リンク",
      value: [],
      type: "list",
      size: 12,
      items: [
        {
          key: "kind",
          label: "種類",
          value: "youtube",
          type: "select",
          options: [
            { label: "YouTube", value: "youtube" },
            { label: "X", value: "x" },
            { label: "ライドリ", value: "raidori" },
            { label: "BOOTH", value: "booth" },
            { label: "その他", value: "other" },
          ],
          size: 2,
        },
        { key: "url", label: "URL", value: "", type: "text", size: 7 },
        { key: "label", label: "表示名(その他のとき)", value: "", type: "text", size: 3 },
      ],
    },
  ],
  // チーム紹介の文章 (行は 1 つだけ)。文章は、空行が段落の区切りになる
  about: (): FormType[] => [
    { key: "summary", label: "トップに出す短い紹介", value: "", type: "multiline", rows: 3, size: 12 },
    { key: "description", label: "チームの紹介(チーム紹介のページ)", value: "", type: "multiline", rows: 6, helperText: "空行で段落が分かれます", size: 12 },
    { key: "league_name", label: "リーグの名前", value: "", type: "text", size: 4 },
    { key: "league_url", label: "リーグの公式サイト", value: "", type: "text", size: 8 },
    { key: "league_description", label: "リーグの説明", value: "", type: "multiline", rows: 6, size: 12 },
    {
      key: "oshi_description",
      label: "推しコメの説明",
      value: "",
      type: "multiline",
      rows: 8,
      helperText: "合言葉そのものは「チーム」の「判定する文言」が出ます",
      size: 12,
    },
    {
      key: "oshi_rewards",
      label: "推しコメの特典",
      value: [],
      type: "list",
      size: 12,
      items: [
        { key: "label", label: "回数(例: 3回)", value: "", type: "text", size: 3 },
        { key: "value", label: "特典(例: オリジナルスマホ壁紙)", value: "", type: "text", size: 9 },
      ],
    },
    {
      key: "oshi_special_title",
      label: "いちばんの特典(大きく出す)",
      value: "",
      type: "text",
      helperText: "例: 珠恋狗ゆらおっぱいマウスパッド。空なら出しません",
      size: 12,
    },
    {
      key: "oshi_special_description",
      label: "いちばんの特典の条件",
      value: "",
      type: "multiline",
      rows: 2,
      helperText: "例: 推しコメ総数1000件突破で、推しコメ回数の多い人から10名にプレゼント！",
      size: 12,
    },
    { key: "oshi_reward_note", label: "特典に添える文(受け取り方など)", value: "", type: "multiline", rows: 3, size: 12 },
  ],
  adminUser: (): FormType[] => [
    { key: "id", label: "ID", value: 0, type: "id", disabled: true, size: 2 },
    { key: "name", label: "名前(Discord)", value: "", type: "text", disabled: true, size: 5 },
    { key: "discord_id", label: "Discord ID", value: "", type: "text", disabled: true, size: 5 },
    {
      key: "role",
      label: "権限",
      value: "editor",
      type: "select",
      options: [
        { label: "オーナー(管理者の承認もできる)", value: "owner" },
        { label: "編集者", value: "editor" },
      ],
      size: 6,
    },
    {
      key: "status",
      label: "状態",
      value: "pending",
      type: "select",
      options: [
        { label: "承認待ち(入れない)", value: "pending" },
        { label: "有効(入れる)", value: "active" },
        { label: "停止中(入れない)", value: "suspended" },
      ],
      size: 6,
    },
  ],
  // ニュースの追加 (本文や公開日時、画像は、追加したあとの編集画面で入れる。追加した時点では下書き)
  newsCreate: (): FormType[] => [{ key: "title", label: "タイトル", value: "", type: "text", rules: required, size: 12 }],
  news: (): FormType[] => [
    { key: "id", label: "ID", value: 0, type: "id", disabled: true, size: 2 },
    { key: "title", label: "タイトル", value: "", type: "text", rules: required, size: 6 },
    {
      key: "published_at",
      label: "公開日時",
      value: null,
      type: "datetime",
      helperText: "空なら下書き。未来の日時なら、その時刻にサイトに出ます",
      size: 4,
    },
    { key: "body", label: "本文", value: "", type: "multiline", rows: 12, size: 12 },
  ],
  events: (): FormType[] => [
    { key: "kind", label: "種類", value: "stream", type: "select", options: eventKinds, size: 4 },
    { key: "title", label: "タイトル", value: "", type: "text", rules: required, size: 8 },
    { key: "starts_at", label: "開始日時", value: null, type: "datetime", rules: required, size: 6 },
    { key: "ends_at", label: "終了日時", value: null, type: "datetime", helperText: "決まっていなければ空のまま", size: 6 },
  ],
  event: (): FormType[] => [
    { key: "id", label: "ID", value: 0, type: "id", disabled: true, size: 2 },
    { key: "kind", label: "種類", value: "stream", type: "select", options: eventKinds, size: 3 },
    { key: "title", label: "タイトル", value: "", type: "text", rules: required, size: 7 },
    { key: "starts_at", label: "開始日時", value: null, type: "datetime", rules: required, size: 4 },
    { key: "ends_at", label: "終了日時", value: null, type: "datetime", helperText: "決まっていなければ空のまま", size: 4 },
    { key: "url", label: "配信・告知の URL", value: "", type: "text", size: 12 },
    { key: "description", label: "説明", value: "", type: "multiline", rows: 5, size: 12 },
  ],
  team: (): FormType[] => [
    { key: "name", label: "チーム名", value: "", type: "text", rules: required, size: 6 },
    { ...slug, helperText: "チームを見分ける名前(半角の英小文字、数字、ハイフン)" },
    {
      key: "phrase",
      label: "推しコメの文言",
      value: "",
      type: "text",
      rules: required,
      helperText: "コメントにこの文言がそのまま含まれていれば、このチームへの推しコメと数えます(例: 彩華推し)",
      size: 8,
    },
    { key: "is_own", label: "このサイトのチーム", value: false, type: "switch", size: 4 },
  ],
  round: (): FormType[] => [
    { key: "season", label: "シーズン", value: 1, type: "number", rules: required, size: 3 },
    { key: "number", label: "第何節", value: 1, type: "number", rules: required, size: 3 },
    { key: "stream_url", label: "本配信の URL", value: "", type: "text", size: 6 },
  ],
};
