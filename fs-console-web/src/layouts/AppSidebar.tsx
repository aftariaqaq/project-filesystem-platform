import { Layout, Menu } from "antd";
import { ActivitySquare, FolderKanban, HardDrive, LayoutDashboard } from "lucide-react";
import { useLocation, useNavigate } from "react-router-dom";

const { Sider } = Layout;

export default function AppSidebar() {
  const navigate = useNavigate();
  const location = useLocation();

  const items = [
    { key: "/overview", icon: <LayoutDashboard size={18} />, label: "总览" },
    { key: "/projects", icon: <FolderKanban size={18} />, label: "项目" },
    { key: "/workspace", icon: <HardDrive size={18} />, label: "工作区" },
    { key: "/operations", icon: <ActivitySquare size={18} />, label: "操作中心" }
  ];

  return (
    <Sider theme="light" width={240} style={{ borderRight: "1px solid #f0f0f0" }}>
      <div
        style={{
          height: 64,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          borderBottom: "1px solid #f0f0f0",
          fontWeight: 800,
          letterSpacing: 1
        }}
      >
        FS-C
      </div>
      <Menu
        mode="inline"
        selectedKeys={[location.pathname]}
        style={{ borderRight: 0, marginTop: 16 }}
        items={items}
        onClick={({ key }) => navigate(key)}
      />
    </Sider>
  );
}