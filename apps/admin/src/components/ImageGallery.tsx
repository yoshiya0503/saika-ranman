import _ from "lodash";
import { useRef, useState } from "react";
import AddPhotoIcon from "@mui/icons-material/AddPhotoAlternateOutlined";
import ArrowBackIcon from "@mui/icons-material/ArrowBackRounded";
import ArrowForwardIcon from "@mui/icons-material/ArrowForwardRounded";
import DeleteIcon from "@mui/icons-material/DeleteOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import Stack from "@mui/material/Stack";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";

type Image = {
  id: number;
  image: string;
};

type Props = {
  // 並び順どおりの画像
  images: Image[];
  onUpload: (file: File) => Promise<void>;
  onDelete: (id: number) => void;
  // 並べ替えたあとの順の ID
  onReorder: (ids: number[]) => void;
};

// 複数の画像を並べて、追加・削除・順番の入れ替えをする欄。どの操作もその場で保存される
export const ImageGallery = (props: Props) => {
  const inputRef = useRef<HTMLInputElement>(null);
  const [isUploading, setIsUploading] = useState(false);

  // まとめて選んだ画像は、選んだ順に 1 枚ずつ足す
  const onChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files ?? []);
    if (_.isEmpty(files)) return;
    setIsUploading(true);
    try {
      for (const file of files) {
        await props.onUpload(file);
      }
    } finally {
      setIsUploading(false);
      // 同じファイルを続けて選び直せるようにする
      if (inputRef.current) inputRef.current.value = "";
    }
  };

  // index 番目を、隣(offset が -1 なら前、+1 なら後ろ)と入れ替える
  const move = (index: number, offset: number) => {
    const ids = _.map(props.images, "id");
    [ids[index], ids[index + offset]] = [ids[index + offset], ids[index]];
    props.onReorder(ids);
  };

  return (
    <Stack spacing={2} sx={{ mb: 4 }}>
      <Typography variant="subtitle1" fontWeight={700}>
        立ち絵
      </Typography>
      <Stack direction="row" spacing={2} sx={{ flexWrap: "wrap", rowGap: 2 }}>
        {_.map(props.images, (image, index) => (
          <Box key={image.id} sx={{ width: 160 }}>
            <Box
              sx={{
                height: 200,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                border: "1px solid",
                borderColor: index === 0 ? "primary.main" : "divider",
                borderRadius: 1,
                bgcolor: "background.paper",
              }}
            >
              <Box component="img" src={image.image} alt={`立ち絵${index + 1}`} sx={{ maxWidth: "100%", maxHeight: "100%", objectFit: "contain" }} />
            </Box>
            <Stack direction="row" alignItems="center" justifyContent="space-between" sx={{ mt: 0.5 }}>
              <Typography variant="caption" color={index === 0 ? "primary" : "text.secondary"} noWrap>
                {index === 0 ? "1枚目・表紙" : `${index + 1}枚目`}
              </Typography>
              <Box sx={{ flexShrink: 0 }}>
                <Tooltip title="前へ">
                  <span>
                    <IconButton size="small" aria-label={`立ち絵${index + 1}を前へ`} disabled={index === 0} onClick={() => move(index, -1)}>
                      <ArrowBackIcon fontSize="small" />
                    </IconButton>
                  </span>
                </Tooltip>
                <Tooltip title="後ろへ">
                  <span>
                    <IconButton size="small" aria-label={`立ち絵${index + 1}を後ろへ`} disabled={index === props.images.length - 1} onClick={() => move(index, 1)}>
                      <ArrowForwardIcon fontSize="small" />
                    </IconButton>
                  </span>
                </Tooltip>
                <Tooltip title="削除">
                  <IconButton size="small" aria-label={`立ち絵${index + 1}を削除`} onClick={() => props.onDelete(image.id)}>
                    <DeleteIcon fontSize="small" />
                  </IconButton>
                </Tooltip>
              </Box>
            </Stack>
          </Box>
        ))}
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
          }}
        >
          <input ref={inputRef} type="file" accept="image/png,image/jpeg,image/webp" multiple hidden onChange={onChange} />
          <Button startIcon={<AddPhotoIcon />} loading={isUploading} onClick={() => inputRef.current?.click()}>
            立ち絵を追加
          </Button>
        </Box>
      </Stack>
      <Typography variant="caption" color="text.secondary">
        1枚目(表紙)が、メンバー一覧のカードとトップに使われます。PNG / JPEG / WebP、1枚 20MB まで。複数まとめて選べます。追加・削除・並べ替えは、その場で保存されます。
      </Typography>
    </Stack>
  );
};

export default ImageGallery;
