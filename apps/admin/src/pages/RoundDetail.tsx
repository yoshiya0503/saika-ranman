import { useRef } from "react";
import UploadFileIcon from "@mui/icons-material/UploadFileRounded";
import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";
import ResourceDetail from "@/components/ResourceDetail";
import ResourceList from "@/components/ResourceList";
import { columns, form } from "@/config";
import Layout from "@/layouts/Layout";
import { type Round, oshiComments, rounds, useImportOshiComments } from "@/queries/oshi";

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

export const RoundDetailPage = () => (
  <Layout title="節の編集">
    <ResourceDetail resource={rounds} form={form.round()} childrenPosition="below">
      {(row) => (
        <>
          <ChatImport row={row} />
          {/* この節で有効になっている推しコメ。取り込むと増える */}
          <ResourceList resource={oshiComments} columns={columns.oshiComments()} params={{ round_id: row.id }} nameOf={(comment) => `${comment.author_name} の推しコメ`} />
        </>
      )}
    </ResourceDetail>
  </Layout>
);

export default RoundDetailPage;
