import { useState } from "react";
import { Layout } from "antd";
import { Outlet } from "react-router-dom";
import AppHeader from "./AppHeader";
import AppSidebar from "./AppSidebar";
import SettingsDrawer from "./SettingsDrawer";

const { Content } = Layout;

export default function MainLayout() {
  const [open, setOpen] = useState(false);

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <AppSidebar />
      <Layout>
        <AppHeader onOpenSettings={() => setOpen(true)} />
        <Content
          style={{
            margin: 24,
            padding: 24,
            background: "#fff",
            borderRadius: 12,
            overflow: "auto"
          }}
        >
          <Outlet />
        </Content>
      </Layout>
      <SettingsDrawer open={open} onClose={() => setOpen(false)} />
    </Layout>
  );
}