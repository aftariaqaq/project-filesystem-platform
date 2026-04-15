import { useState } from "react";
import { Button, Card, Form, Input, Popconfirm, Space, Table, message } from "antd";
import { useMutation } from "@tanstack/react-query";
import { Lock, RefreshCw, Unlock } from "lucide-react";
import { api } from "@/api/services";
import type { LockRecord } from "@/types";

interface LocksPanelProps {
  projectId: string;
}

export default function LocksPanel({ projectId }: LocksPanelProps) {
  const [form] = Form.useForm();
  const [locks, setLocks] = useState<LockRecord[]>([]);

  const acquireMutation = useMutation({
    mutationFn: (values: { path: string; owner_user: string; owner_agent: string }) =>
      api.acquireLock(projectId, values),
    onSuccess: (response) => {
      setLocks((current) => [response.data, ...current]);
      form.resetFields();
      message.success("文件锁获取成功。");
    }
  });

  const renewMutation = useMutation({
    mutationFn: (lock: LockRecord) => api.renewLock(projectId, lock.lock_id, lock.token),
    onSuccess: () => message.success("文件锁续租成功。")
  });

  const releaseMutation = useMutation({
    mutationFn: (lock: LockRecord) => api.releaseLock(projectId, lock.lock_id, lock.token),
    onSuccess: (_, lock) => {
      setLocks((current) => current.filter((item) => item.lock_id !== lock.lock_id));
      message.success("文件锁已释放。");
    }
  });

  return (
    <Card
      size="small"
      title={
        <>
          <Lock size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
          文件锁
        </>
      }
    >
      <Form form={form} layout="vertical" onFinish={(values) => acquireMutation.mutate(values)}>
        <Form.Item label="路径" name="path" rules={[{ required: true }]}>
          <Input placeholder="/workspace/..." />
        </Form.Item>
        <Space style={{ display: "flex" }}>
          <Form.Item label="持有用户" name="owner_user" rules={[{ required: true }]} style={{ flex: 1 }}>
            <Input />
          </Form.Item>
          <Form.Item
            label="持有代理"
            name="owner_agent"
            rules={[{ required: true }]}
            style={{ flex: 1 }}
          >
            <Input />
          </Form.Item>
        </Space>
        <Button htmlType="submit" loading={acquireMutation.isPending}>
          获取文件锁
        </Button>
      </Form>

      <Table
        style={{ marginTop: 16 }}
        rowKey="lock_id"
        size="small"
        pagination={false}
        dataSource={locks}
        columns={[
          { title: "路径", dataIndex: "path", ellipsis: true },
          { title: "锁 ID", dataIndex: "lock_id", width: 120 },
          { title: "令牌", dataIndex: "token", width: 120 },
          { title: "过期时间", dataIndex: "expires_at", width: 180 },
          {
            title: "操作",
            width: 160,
            render: (_, lock) => (
              <Space>
                <Button
                  size="small"
                  icon={<RefreshCw size={14} />}
                  onClick={() => renewMutation.mutate(lock)}
                />
                <Popconfirm
                  title="确认释放这个文件锁？"
                  onConfirm={() => releaseMutation.mutate(lock)}
                >
                  <Button danger size="small" icon={<Unlock size={14} />} />
                </Popconfirm>
              </Space>
            )
          }
        ]}
      />
    </Card>
  );
}