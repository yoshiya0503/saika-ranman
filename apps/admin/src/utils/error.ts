import _ from "lodash";
import axios from "axios";

// サーバーのエラーは { error: "..." }、入力の検証の失敗は { error: "validation failed", fields: { 項目: 理由 } }。
// 文言は英語の決まった文なので、画面に出すときに日本語にする。

const messages: Record<string, string> = {
  "unsupported image type": "画像は PNG、JPEG、WebP のいずれかにしてください",
  "file is required": "画像を選んでください",
  "file is too large": "画像が大きすぎます",
  "cannot change your own role or status": "自分自身の権限や状態は変えられません",
  "cannot delete yourself": "自分自身は削除できません",
  "invalid request body": "入力の形式が正しくありません",
};

const statuses: Record<number, string> = {
  401: "ログインしてください",
  403: "この操作はオーナーだけができます",
  404: "見つかりません",
  409: "同じ値がすでに使われています",
  413: "画像が大きすぎます",
};

const fields: Record<string, string> = {
  slug: "URL用の名前",
  name: "名前",
  title: "二つ名",
  profile: "自己紹介",
  color: "メンバーカラー",
  label: "見出し・表示名",
  value: "詳細の内容",
  kind: "リンクの種類",
  url: "リンクのURL",
  role: "権限",
  status: "状態",
};

const reasons: Record<string, string> = {
  required: "入力してください",
  slug: "半角の英小文字、数字、ハイフンで入力してください",
  color: "#E72323 の形で入力してください",
  http_url: "https:// から始まる URL を入力してください",
};

// describeError は、失敗の理由を画面に出す 1 文にする。
export const describeError = (e: unknown): string => {
  if (!axios.isAxiosError(e)) return "予期しないエラーが起きました";
  if (!e.response) return "サーバーに接続できません";

  const data = e.response.data;
  if (_.isPlainObject(data?.fields)) {
    return _.map(data.fields as Record<string, string>, (reason, field) => {
      const name = fields[field] ?? field;
      // 理由は "max=100" のように値が付くことがある
      return `${name}: ${reasons[reason] ?? (_.startsWith(reason, "max=") ? `${reason.slice(4)} 文字までにしてください` : reason)}`;
    }).join(" / ");
  }
  if (_.isString(data?.error) && messages[data.error]) return messages[data.error];
  return statuses[e.response.status] ?? (_.isString(data?.error) ? data.error : e.response.statusText);
};
