import { RouterProvider, createBrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import Login from "@/pages/Login";
import Members from "@/pages/Members";
import MemberDetail from "@/pages/MemberDetail";
import AdminUsers from "@/pages/AdminUsers";
import AdminUserDetail from "@/pages/AdminUserDetail";
import ErrorPage from "@/pages/ErrorPage";

// ログインの確認は Layout がする(未ログインなら /authentication へ送る)
const Component = () => (
  <Routes>
    <Route path="/authentication" element={<Login />} />
    <Route path="/" element={<Navigate to="/members" replace />} />
    <Route path="/members" element={<Members />} />
    <Route path="/members/:id" element={<MemberDetail />} />
    <Route path="/admin-users" element={<AdminUsers />} />
    <Route path="/admin-users/:id" element={<AdminUserDetail />} />
    <Route path="*" element={<ErrorPage />} />
  </Routes>
);

const router = createBrowserRouter([{ path: "*", Component }], { basename: "/admin" });

export const Router = () => <RouterProvider router={router} />;

export default Router;
