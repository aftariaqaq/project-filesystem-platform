import { useEffect } from "react";
import { Alert, Button, Divider, Drawer, Form, Input, Space, message } from "antd";
import { KeyRound, Link } from "lucide-react";
import { useConfigStore } from "@/store/useConfigStore";

interface SettingsDrawerProps {
  open: boolean;
  onClose: () => void;
}

export default function SettingsDrawer({ open, onClose }: SettingsDrawerProps) {
  const [form] = Form.useForm();
  const config = useConfigStore();

  useEffect(() => {
    if (open) {
      form.setFieldsValue({
        apiBaseUrl: config.apiBaseUrl,
        controlToken: config.controlToken,
        dataToken: config.dataToken,
        collectionToken: config.collectionToken,
        adminToken: config.adminToken
      });
    }
  }, [config, form, open]);

  return (
    <Drawer
      title="连接设置"
      placement="right"
      width={460}
      open={open}
      onClose={onClose}
      destroyOnClose={false}
    >
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 24 }}
        message="可以随时修改令牌"
        description="修改会保存在本地，并在下一次请求时立即生效。"
      />

      <Form
        form={form}
        layout="vertical"
        onFinish={(values) => {
          config.updateConfig(values);
          message.success("连接配置已更新。");
          onClose();
        }}
      >
        <Form.Item label={<Space><Link size={16} />API 基础地址</Space>} name="apiBaseUrl">
          <Input placeholder="/api" />
        </Form.Item>

        <Divider orientation="left">
          <Space>
            <KeyRound size={16} />
            令牌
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

        <div style={{ display: "flex", justifyContent: "space-between" }}>
          <Space>
            <Button
              onClick={() => {
                config.resetToDefault();
                form.setFieldsValue(useConfigStore.getState());
                message.info("已恢复默认配置。");
              }}
            >
              恢复默认
            </Button>
            <Button
              danger
              onClick={() => {
                config.clearConfig();
                form.setFieldsValue(useConfigStore.getState());
                message.warning("连接配置已清空。");
              }}
            >
              清空
            </Button>
          </Space>
          <Button type="primary" htmlType="submit">
            保存
          </Button>
        </div>
      </Form>
    </Drawer>
  );
}