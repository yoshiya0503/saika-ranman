import React, { Suspense } from "react";
import { createRoot } from "react-dom/client";
import axios from "axios";
import { ThemeProvider } from "@mui/material/styles";
import CssBaseline from "@mui/material/CssBaseline";
import { QueryClientProvider } from "@tanstack/react-query";
import Router from "@/router";
import ErrorBoundary from "@/components/ErrorBoundary";
import Loading from "@/components/Loading";
import { authQueries } from "@/queries/authentication";
import { queryClient } from "@/queryClient";
import { theme } from "@/theme";

// API はサイトと同じサーバーにある。ログイン状態は Cookie で送られるので、トークンを持ち回らない
axios.defaults.baseURL = "/api";

// ログインが切れていたら「ログインしていない」に書き換える。Layout がそれを見てログイン画面に戻す
axios.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      queryClient.setQueryData(authQueries.me().queryKey, null);
    }
    return Promise.reject(error);
  },
);

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <QueryClientProvider client={queryClient}>
        <ErrorBoundary onReset={() => queryClient.resetQueries()}>
          <Suspense fallback={<Loading />}>
            <Router />
          </Suspense>
        </ErrorBoundary>
      </QueryClientProvider>
    </ThemeProvider>
  </React.StrictMode>,
);
