import { Button, Layout, Space, Tag, Typography } from "antd";
import { Settings, Zap, ZapOff } from "lucide-react";
import { useConfigStore } from "@/store/useConfigStore";

const { Header } = Layout;
const { Text } = Typography;

interface AppHeaderProps {
  onOpenSettings: () => void;
}

export default function AppHeader({ onOpenSettings }: AppHeaderProps) {
  const apiBaseUrl = useConfigStore((state) => state.apiBaseUrl);
  const currentProjectId = useConfigStore((state) => state.currentProjectId);

  return (
    <Header
      style={{
        background: "#fff",
        borderBottom: "1px solid #f0f0f0",
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
        padding: "0 24px"
      }}
    >
      <Text strong style={{ fontSize: 16 }}>
        项目文件系统控制台
      </Text>
      <Space>
        <Tag
          color={apiBaseUrl ? "success" : "error"}
          icon={apiBaseUrl ? <Zap size={12} /> : <ZapOff size={12} />}
        >
          {apiBaseUrl || "未连接"}
        </Tag>
        <Tag color={currentProjectId ? "processing" : "default"}>
          {currentProjectId || "未选择项目"}
        </Tag>
        <Button type="primary" ghost icon={<Settings size={16} />} onClick={onOpenSettings}>
          连接设置
        </Button>
      </Space>
    </Header>
  );
}