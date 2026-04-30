import React from "react";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { ConfigProvider } from "antd";
import zhCN from "antd/locale/zh_CN";

import AppLayout from "./components/Layout/AppLayout";
import Dashboard from "./pages/Dashboard";
import Zones from "./pages/Zones";
import ZoneDetail from "./pages/ZoneDetail";
import Servers from "./pages/Servers";
import Login from "./pages/Login";
import Settings from "./pages/Settings";
import AuditLog from "./pages/AuditLog";
import UsersPage from "./pages/Users";

const App: React.FC = () => {
  return (
    <ConfigProvider locale={zhCN}>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<Login />} />
          <Route path="/" element={<AppLayout />}>
            <Route index element={<Dashboard />} />
            <Route path="zones" element={<Zones />} />
            <Route path="zones/:id" element={<ZoneDetail />} />
            <Route path="servers" element={<Servers />} />
            <Route path="audit" element={<AuditLog />} />
            <Route path="settings" element={<Settings />} />
            <Route path="users" element={<UsersPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </ConfigProvider>
  );
};

export default App;
