import { useRef, useState } from "react";
import UploadFileIcon from "@mui/icons-material/UploadFileRounded";
import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import ResourceDetail from "@/components/ResourceDetail";
import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { type Round, oshiComments, rounds, useImportOshiComments, useImportSupporterNames } from "@/queries/oshi";

// 本配信のチャットの CSV を取り込む欄
const ChatImport = ({ row }: { row: Round }) => {
  const inputRef = useRef<HTMLInputElement>(null);
  const importComments = useImportOshiComments(row.id);

  const onChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) importComments.mutate(file);
    // 同じファイルを続けて選び直せるようにする
    e.target.value = "";
  };

  return (
    <Stack spacing={2} sx={{ mt: 5 }} alignItems="flex-start">
      <Alert severity="info">
        本配信のチャットの CSV を取り込むと、登録したチームの文言を含むコメントを推しコメとして数えます。1 人につき、この節で最初の 1
        件だけが有効です。同じ CSV を何度取り込んでも、数は増えません。
        <br />
        CSV の 1 行目は見出しで、次の列が必要です: author_channel_id, author_name, text, commented_at(例: 2027-01-10 20:15:00、日本時間)
      </Alert>
      <input ref={inputRef} type="file" accept=".csv,text/csv" hidden onChange={onChange} />
      <Button variant="contained" startIcon={<UploadFileIcon />} loading={importComments.isPending} onClick={() => inputRef.current?.click()}>
        チャットの CSV を取り込む
      </Button>
    </Stack>
  );
};

// 推しコメしてくれた人の名前の一覧を貼って入れる欄
const NamesImport = ({ row }: { row: Round }) => {
  const [names, setNames] = useState("");
  const importNames = useImportSupporterNames(row.id);

  return (
    <Stack spacing={2} sx={{ mt: 5 }} alignItems="flex-start">
      <Alert severity="info">
        この節に推しコメしてくれた人の名前を、1 行に 1 人で貼ってください(例: @かずま0904)。頭の @ は外して記録します。サイトのチームへの推しコメとして数えます。
        <br />
        同じ名前は、この節では 1 回だけ数えます。あとから足りない人だけを貼っても、全員を貼り直しても、数は増えません。
        節が違えば、同じ人をもう一度数えます。
      </Alert>
      <TextField
        label="名前の一覧"
        multiline
        minRows={4}
        maxRows={14}
        fullWidth
        value={names}
        onChange={(e) => setNames(e.target.value)}
        placeholder={"@かずま0904\n@三元牌のカブ"}
      />
      <Button
        variant="contained"
        disabled={names.trim() === ""}
        loading={importNames.isPending}
        onClick={() => importNames.mutate(names, { onSuccess: () => setNames("") })}
      >
        名前を入れる
      </Button>
    </Stack>
  );
};

export const RoundDetailPage = () => (
  <Layout title="節の編集">
    <ResourceDetail resource={rounds} form={form.round()} childrenPosition="below">
      {(row) => (
        <>
          <NamesImport row={row} />
          <ChatImport row={row} />
          {/* この節で有効になっている推しコメ。取り込むと増える */}
          <ResourceList resource={oshiComments} columns={columns.oshiComments()} params={{ round_id: row.id }} nameOf={(comment) => `${comment.author_name} の推しコメ`} />
        </>
      )}
    </ResourceDetail>
  </Layout>
);

export default RoundDetailPage;
