import { Button, Card, Form, Input, Modal, Space, Typography, message } from "antd";
import { useMutation } from "@tanstack/react-query";
import { Search, ShieldAlert } from "lucide-react";
import { api } from "@/api/services";

const { Paragraph } = Typography;

interface AdminPanelProps {
  projectId: string;
}

export default function AdminPanel({ projectId }: AdminPanelProps) {
  const [forceForm] = Form.useForm();
  const [jobForm] = Form.useForm();
  const [aclForm] = Form.useForm();

  const forceReleaseMutation = useMutation({
    mutationFn: (lockId: string) => api.forceReleaseLock(projectId, lockId),
    onSuccess: () => message.success("已强制释放文件锁。")
  });

  const jobMutation = useMutation({
    mutationFn: (jobId: string) => api.getJob(jobId),
    onSuccess: (response) =>
      Modal.info({
        title: "任务结果",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      })
  });

  const aclMutation = useMutation({
    mutationFn: (values: {
      path: string;
      subject: string;
      permissions: string;
      effect: string;
      reason: string;
    }) =>
      api.createExceptionAcl(projectId, {
        path: values.path,
        subject_type: "user",
        subject: values.subject,
        permissions: values.permissions
          .split(",")
          .map((item) => item.trim())
          .filter(Boolean),
        effect: values.effect,
        reason: values.reason
      }),
    onSuccess: (response) => {
      message.success("例外 ACL 已创建。");
      Modal.success({
        title: "例外 ACL 创建结果",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      });
    }
  });

  return (
    <Card
      size="small"
      title={
        <>
          <ShieldAlert size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
          管理操作
        </>
      }
    >
      <Paragraph type="secondary">
        这里的操作使用管理面令牌，请谨慎执行。
      </Paragraph>

      <Form
        form={forceForm}
        layout="inline"
        onFinish={(values) => forceReleaseMutation.mutate(values.lock_id)}
      >
        <Form.Item label="锁 ID" name="lock_id" rules={[{ required: true }]}>
          <Input placeholder="lk-123" />
        </Form.Item>
        <Button danger htmlType="submit" loading={forceReleaseMutation.isPending}>
          强制释放
        </Button>
      </Form>

      <Form
        form={jobForm}
        layout="inline"
        onFinish={(values) => jobMutation.mutate(values.job_id)}
        style={{ marginTop: 16 }}
      >
        <Form.Item label="任务 ID" name="job_id" rules={[{ required: true }]}>
          <Input placeholder="job-123" />
        </Form.Item>
        <Button htmlType="submit" icon={<Search size={14} />} loading={jobMutation.isPending}>
          查询任务
        </Button>
      </Form>

      <Form
        form={aclForm}
        layout="vertical"
        onFinish={(values) => aclMutation.mutate(values)}
        style={{ marginTop: 24 }}
      >
        <Space style={{ display: "flex" }}>
          <Form.Item label="路径" name="path" rules={[{ required: true }]} style={{ flex: 1 }}>
            <Input placeholder="/workspace/..." />
          </Form.Item>
          <Form.Item
            label="主体"
            name="subject"
            rules={[{ required: true }]}
            style={{ flex: 1 }}
          >
            <Input placeholder="expert.wang" />
          </Form.Item>
        </Space>
        <Space style={{ display: "flex" }}>
          <Form.Item
            label="权限"
            name="permissions"
            initialValue="write"
            style={{ flex: 1 }}
          >
            <Input placeholder="read,write" />
          </Form.Item>
          <Form.Item label="效果" name="effect" initialValue="allow" style={{ flex: 1 }}>
            <Input />
          </Form.Item>
        </Space>
        <Form.Item label="原因" name="reason" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={aclMutation.isPending}>
          创建例外 ACL
        </Button>
      </Form>
    </Card>
  );
}