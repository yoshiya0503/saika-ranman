import { useRef, useState } from "react";
import CloudUploadIcon from "@mui/icons-material/CloudUpload";
import DeleteIcon from "@mui/icons-material/DeleteOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";

type Props = {
  label: string;
  url?: string;
  onUpload: (file: File) => Promise<void>;
  // 指定すると、画像があるときに「削除」を出す
  onDelete?: () => void;
};

// 今の画像の表示と、差し替えのボタン。選んだ時点でアップロードする
export const ImageUpload = (props: Props) => {
  const inputRef = useRef<HTMLInputElement>(null);
  const [isUploading, setIsUploading] = useState(false);

  const onChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setIsUploading(true);
    try {
      await props.onUpload(file);
    } finally {
      setIsUploading(false);
      // 同じファイルを続けて選び直せるようにする
      if (inputRef.current) inputRef.current.value = "";
    }
  };

  return (
    <Stack direction="row" spacing={3} alignItems="center" sx={{ mb: 4 }}>
      <Box
        sx={{
          width: 160,
          height: 200,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          border: "1px dashed",
          borderColor: "divider",
          borderRadius: 1,
          bgcolor: "background.paper",
        }}
      >
        {props.url ? (
          <Box component="img" src={props.url} alt="" sx={{ maxWidth: "100%", maxHeight: "100%", objectFit: "contain" }} />
        ) : (
          <Typography variant="caption" color="text.secondary">
            未登録
          </Typography>
        )}
      </Box>
      <Stack spacing={1} alignItems="flex-start">
        <input ref={inputRef} type="file" accept="image/png,image/jpeg,image/webp" hidden onChange={onChange} />
        <Button variant="contained" startIcon={<CloudUploadIcon />} loading={isUploading} onClick={() => inputRef.current?.click()}>
          {props.label}
        </Button>
        {props.url && props.onDelete && (
          <Button variant="text" color="inherit" size="small" startIcon={<DeleteIcon />} onClick={props.onDelete}>
            画像を削除
          </Button>
        )}
        <Typography variant="caption" color="text.secondary">
          PNG / JPEG / WebP、20MB まで。選ぶとすぐに差し替わります。
        </Typography>
      </Stack>
    </Stack>
  );
};

export default ImageUpload;
