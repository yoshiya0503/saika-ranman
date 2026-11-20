import React, { Suspense } from "react";
import { createRoot } from "react-dom/client";
import axios from "axios";
import { ThemeProvider } from "@mui/material/styles";
import CssBaseline from "@mui/material/CssBaseline";
import Router from "@/router";
import Loading from "@/components/Loading";
import { theme } from "@/theme";
import { useStore } from "@/stores";

// API はサイトと同じサーバーにある。ログイン状態は Cookie で送られるので、トークンを持ち回らない
axios.defaults.baseURL = "/api";

// ログインが切れていたら、ログイン画面に戻す
axios.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      useStore.setState({ me: null });
    }
    return Promise.reject(error);
  },
);

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Suspense fallback={<Loading />}>
        <Router />
      </Suspense>
    </ThemeProvider>
  </React.StrictMode>,
);
