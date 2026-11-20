import { createTheme } from "@mui/material/styles";

// サイトと同じ赤と金。管理画面は長く文字を読むので、背景は明るくしている
export const colors = {
  crimson: "#990100",
  gold: "#A8831A",
  ink: "#2A2A2A",
  paper: "#F4EFE6",
  line: "#D9D2C5",
};

export const theme = createTheme({
  palette: {
    mode: "light",
    primary: { main: colors.crimson },
    secondary: { main: colors.gold },
    background: { default: "#F7F4EE", paper: "#FFFFFF" },
    text: { primary: colors.ink, secondary: "#6B6B6B" },
    divider: colors.line,
  },
  components: {
    MuiButton: {
      styleOverrides: {
        contained: { color: "#FFFFFF" },
      },
    },
    MuiDrawer: {
      styleOverrides: {
        paper: { border: "none" },
      },
    },
  },
  typography: {
    fontFamily: ['"Hiragino Sans"', '"Noto Sans JP"', '"Yu Gothic"', "sans-serif"].join(","),
  },
});

export default theme;
