import _ from "lodash";
import axios from "axios";

// サーバーのエラーは { error: "..." }、入力の検証の失敗は { error: "validation failed", fields: { 項目: 理由 } }。
// 文言は英語の決まった文なので、画面に出すときに日本語にする。

const messages: Record<string, string> = {
  "unsupported image type": "画像は PNG、JPEG、WebP のいずれかにしてください",
  "file is required": "画像を選んでください",
  "file is too large": "画像が大きすぎます",
  "image is fully transparent": "何も描かれていない画像です",
  "image dimensions are too large": "画像の縦横が大きすぎます。縮小してから上げてください",
  "cannot change your own role or status": "自分自身の権限や状態は変えられません",
  "cannot delete yourself": "自分自身は削除できません",
  "invalid id": "見つかりません",
  "invalid request body": "入力の形式が正しくありません",
  "another team is already marked as own": "「このサイトのチーム」にできるのは 1 チームだけです",
  "referenced record not found": "ほかのデータから使われているため、できません(チームや節は、推しコメが残っていると削除できません)",
  "csv is empty": "CSV が空です",
  "youtube api key is not configured": "YouTube の API キーが設定されていません(サーバーの設定 youtube_api_key)",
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
  phrase: "推しコメの文言",
  season: "シーズン",
  number: "第何節",
  stream_url: "本配信の URL",
  body: "本文",
  published_at: "公開日時",
  description: "説明",
  starts_at: "開始日時",
  ends_at: "終了日時",
  status: "状態",
};

const reasons: Record<string, string> = {
  required: "入力してください",
  slug: "半角の英小文字、数字、ハイフンで入力してください",
  color: "#E72323 の形で入力してください",
  http_url: "https:// から始まる URL を入力してください",
  "gt=0": "1 以上の数を入力してください",
  "gtfield=StartsAt": "開始日時より後にしてください",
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
  // CSV の取り込みの失敗は、何行目かが付いてくる (csv line 7: commented_at is not a time)
  const csvLine = _.isString(data?.error) ? /^csv line (\d+): (.*)$/.exec(data.error) : null;
  if (csvLine) return `CSV の ${csvLine[1]} 行目を読めません(${csvLine[2]})。何も取り込んでいません。`;
  if (_.isString(data?.error) && _.startsWith(data.error, "csv is missing columns")) {
    return `CSV に必要な列がありません(${data.error.replace("csv is missing columns: ", "")})`;
  }
  return statuses[e.response.status] ?? (_.isString(data?.error) ? data.error : e.response.statusText);
};
