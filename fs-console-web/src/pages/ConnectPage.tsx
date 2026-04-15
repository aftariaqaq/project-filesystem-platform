import { useEffect } from "react";
import { Button, Card, Divider, Form, Input, Space, Typography, message } from "antd";
import { Database, KeyRound, Link as LinkIcon } from "lucide-react";
import { useNavigate } from "react-router-dom";
import { useConfigStore } from "@/store/useConfigStore";

const { Title, Text } = Typography;

export default function ConnectPage() {
  const [form] = Form.useForm();
  const navigate = useNavigate();
  const config = useConfigStore();

  useEffect(() => {
    form.setFieldsValue({
      apiBaseUrl: config.apiBaseUrl,
      controlToken: config.controlToken,
      dataToken: config.dataToken,
      collectionToken: config.collectionToken,
      adminToken: config.adminToken
    });
  }, [config, form]);

  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        background:
          "linear-gradient(135deg, rgba(15,23,42,0.08), rgba(22,119,255,0.08), rgba(249,115,22,0.08))",
        padding: 24
      }}
    >
      <Card style={{ width: 520 }}>
        <Space direction="vertical" size={8} style={{ width: "100%", textAlign: "center" }}>
          <Database size={44} color="#1677ff" style={{ alignSelf: "center" }} />
          <Title level={3} style={{ margin: 0 }}>
            FS Console Web
          </Title>
          <Text type="secondary">
            配置平台地址和四类 Bearer Token。
          </Text>
        </Space>

        <Form
          form={form}
          layout="vertical"
          style={{ marginTop: 24 }}
          onFinish={(values) => {
            config.updateConfig(values);
            message.success("连接配置已保存。");
            navigate("/overview");
          }}
        >
          <Form.Item label={<Space><LinkIcon size={16} />API 基础地址</Space>} name="apiBaseUrl">
            <Input />
          </Form.Item>
          <Divider>
            <Space>
              <KeyRound size={14} />
              接口面令牌
            </Space>
          </Divider>
          <Form.Item label="控制面令牌" name="controlToken">
            <Input.Password />
          </Form.Item>
          <Form.Item label="数据面令牌" name="dataToken">
            <Input.Password />
          </Form.Item>
          <Form.Item label="采集面令牌" name="collectionToken">
            <Input.Password />
          </Form.Item>
          <Form.Item label="管理面令牌" name="adminToken">
            <Input.Password />
          </Form.Item>
          <Button block type="primary" htmlType="submit">
            保存并进入
          </Button>
        </Form>
      </Card>
    </div>
  );
}