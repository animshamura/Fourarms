import { Navigate, NavLink, Outlet, Route, Routes } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { api, ApiError } from "./api";
import { useAuth } from "./auth";
import { visibleNav } from "./nav";
import Login from "./pages/Login";
import Register from "./pages/Register";
import Dashboard from "./pages/Dashboard";
import Departments from "./pages/Departments";
import Employees from "./pages/Employees";
import Audit from "./pages/Audit";
import Teams from "./pages/Teams";
import Invitations from "./pages/Invitations";
import Notifications from "./pages/Notifications";
import Intel from "./pages/Intel";
import Flow from "./pages/Flow";
import Guard from "./pages/Guard";
import Nexus from "./pages/Nexus";

function Layout() {
  const { logout } = useAuth();
  const perms = useQuery({ queryKey: ["perms"], queryFn: () => api<string[]>("/api/v1/me/permissions") });
  if (perms.error instanceof ApiError && perms.error.status === 401) { logout(); return null; }
  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark" aria-hidden="true">F</div>
          <div>Four Arms<span>WORKSPACE</span></div>
        </div>
        <nav aria-label="Main">
          {visibleNav(perms.data ?? []).map((n) => (
            <NavLink key={n.to} to={n.to} end={n.to === "/"}>{n.label}</NavLink>
          ))}
        </nav>
        <button className="sign-out" onClick={logout}>
          <span aria-hidden="true">↗</span> Sign out
        </button>
      </aside>
      <main className="main-content"><Outlet /></main>
    </div>
  );
}

function Protected() {
  const { authed } = useAuth();
  return authed ? <Layout /> : <Navigate to="/login" replace />;
}

export default function App() {
  const { authed } = useAuth();
  return (
    <Routes>
      <Route path="/login" element={authed ? <Navigate to="/" replace /> : <Login />} />
      <Route path="/register" element={authed ? <Navigate to="/" replace /> : <Register />} />
      <Route element={<Protected />}>
        <Route index element={<Dashboard />} />
        <Route path="departments" element={<Departments />} />
        <Route path="employees" element={<Employees />} />
        <Route path="teams" element={<Teams />} />
        <Route path="invitations" element={<Invitations />} />
        <Route path="notifications" element={<Notifications />} />
        <Route path="intel" element={<Intel />} />
        <Route path="flow" element={<Flow />} />
        <Route path="guard" element={<Guard />} />
        <Route path="nexus" element={<Nexus />} />
        <Route path="audit" element={<Audit />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
