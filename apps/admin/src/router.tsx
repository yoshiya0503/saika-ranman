import { RouterProvider, createBrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import Login from "@/pages/Login";
import Members from "@/pages/Members";
import MemberDetail from "@/pages/MemberDetail";
import AdminUsers from "@/pages/AdminUsers";
import AdminUserDetail from "@/pages/AdminUserDetail";
import ErrorPage from "@/pages/ErrorPage";
import News from "@/pages/News";
import NewsDetail from "@/pages/NewsDetail";
import Events from "@/pages/Events";
import EventDetail from "@/pages/EventDetail";
import Teams from "@/pages/Teams";
import TeamDetail from "@/pages/TeamDetail";
import Rounds from "@/pages/Rounds";
import RoundDetail from "@/pages/RoundDetail";
import OshiComments from "@/pages/OshiComments";
import Streams from "@/pages/Streams";
import About from "@/pages/About";

// ログインの確認は Layout がする(未ログインなら /authentication へ送る)
const Component = () => (
  <Routes>
    <Route path="/authentication" element={<Login />} />
    <Route path="/" element={<Navigate to="/members" replace />} />
    <Route path="/about" element={<About />} />
    <Route path="/members" element={<Members />} />
    <Route path="/members/:id" element={<MemberDetail />} />
    <Route path="/news" element={<News />} />
    <Route path="/news/:id" element={<NewsDetail />} />
    <Route path="/events" element={<Events />} />
    <Route path="/events/:id" element={<EventDetail />} />
    <Route path="/streams" element={<Streams />} />
    <Route path="/teams" element={<Teams />} />
    <Route path="/teams/:id" element={<TeamDetail />} />
    <Route path="/rounds" element={<Rounds />} />
    <Route path="/rounds/:id" element={<RoundDetail />} />
    <Route path="/oshi-comments" element={<OshiComments />} />
    <Route path="/admin-users" element={<AdminUsers />} />
    <Route path="/admin-users/:id" element={<AdminUserDetail />} />
    <Route path="*" element={<ErrorPage />} />
  </Routes>
);

const router = createBrowserRouter([{ path: "*", Component }], { basename: "/admin" });

export const Router = () => <RouterProvider router={router} />;

export default Router;
