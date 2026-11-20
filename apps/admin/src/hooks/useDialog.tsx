import { useState, useCallback } from "react";

// ダイアログの開閉と、開いたときに渡された対象(削除する行など)を持つ
export const useDialog = <T,>() => {
  const [open, setOpen] = useState(false);
  const [data, setData] = useState<T>();

  const openDialog = useCallback((data?: T) => {
    setData(data);
    setOpen(true);
  }, []);

  const closeDialog = useCallback(() => {
    setOpen(false);
  }, []);

  return [open, openDialog, closeDialog, data] as const;
};

export default useDialog;
