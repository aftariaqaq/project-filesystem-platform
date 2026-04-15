import { Alert, Badge, Button, Card, Descriptions, Spin, Typography } from "antd";
import { useQuery } from "@tanstack/react-query";
import { Activity, Server } from "lucide-react";
import { useNavigate } from "react-router-dom";
import { api } from "@/api/services";
import { useConfigStore } from "@/store/useConfigStore";

const { Title, Text } = Typography;

export default function OverviewPage() {
  const navigate = useNavigate();
  const config = useConfigStore();
  const healthQuery = useQuery({
    queryKey: ["health", config.apiBaseUrl],
    queryFn: async () => {
      const response = await api.checkHealth();
      return response.data;
    },
    retry: false
  });

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 24, maxWidth: 1200 }}>
      <div>
        <Title level={4} style={{ marginTop: 0 }}>
          系统总览
        </Title>
        <Text type="secondary">
          这里展示服务健康状态、连接配置和令牌就绪情况。
        </Text>
      </div>

      <Card
        title={
          <>
            <Activity size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
            健康检查
          </>
        }
        extra={<Button onClick={() => healthQuery.refetch()}>刷新</Button>}
      >
        {healthQuery.isLoading ? (
          <Spin tip="正在检查后端健康状态..." />
        ) : healthQuery.isError ? (
          <Alert
            type="error"
            showIcon
            message="无法连接后端"
            description="健康检查失败，请确认 API 基础地址或后端服务可用性。"
            action={
              <Button size="small" danger onClick={() => navigate("/connect")}>
                去连接页
              </Button>
            }
          />
        ) : (
          <Alert
            type="success"
            showIcon
            message="后端运行正常"
            description={<pre>{JSON.stringify(healthQuery.data, null, 2)}</pre>}
          />
        )}
      </Card>

      <Card
        title={
          <>
            <Server size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
            连接摘要
          </>
        }
      >
        <Descriptions column={1} bordered size="small">
          <Descriptions.Item label="API 基础地址">
            <Badge
              status={config.apiBaseUrl ? "processing" : "error"}
              text={config.apiBaseUrl || "未配置"}
            />
          </Descriptions.Item>
          <Descriptions.Item label="控制面令牌">
            {config.controlToken ? "已配置" : "缺失"}
          </Descriptions.Item>
          <Descriptions.Item label="数据面令牌">
            {config.dataToken ? "已配置" : "缺失"}
          </Descriptions.Item>
          <Descriptions.Item label="采集面令牌">
            {config.collectionToken ? "已配置" : "缺失"}
          </Descriptions.Item>
          <Descriptions.Item label="管理面令牌">
            {config.adminToken ? "已配置" : "缺失"}
          </Descriptions.Item>
        </Descriptions>
      </Card>
    </div>
  );
}