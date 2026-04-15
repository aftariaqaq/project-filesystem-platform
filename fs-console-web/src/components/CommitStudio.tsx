import { useState } from "react";
import { Button, Card, Form, Input, Modal, Space, Typography, message } from "antd";
import { useMutation } from "@tanstack/react-query";
import { GitCommit, Upload } from "lucide-react";
import { api } from "@/api/services";
import type { CommitResponse, ContentObjectResponse } from "@/types";

const { Paragraph, Text } = Typography;

interface CommitStudioProps {
  projectId: string;
}

export default function CommitStudio({ projectId }: CommitStudioProps) {
  const [contentForm] = Form.useForm();
  const [commitForm] = Form.useForm();
  const [uploadedObject, setUploadedObject] = useState<ContentObjectResponse | null>(null);

  const uploadMutation = useMutation({
    mutationFn: (values: { content: string; content_type: string }) =>
      api.createContentObject(projectId, values),
    onSuccess: (response) => {
      setUploadedObject(response.data);
      commitForm.setFieldValue("content_ref", response.data.content_ref);
      message.success("内容对象上传成功。");
    }
  });

  const commitMutation = useMutation({
    mutationFn: (values: {
      base_snapshot_id: string;
      message: string;
      author_user: string;
      author_agent: string;
      path: string;
      content_ref: string;
      base_file_version_id?: string;
      lock_token?: string;
    }) =>
      api.createCommit(projectId, {
        base_snapshot_id: values.base_snapshot_id,
        message: values.message,
        author_user: values.author_user,
        author_agent: values.author_agent,
        operations: [
          {
            op: "update_file",
            path: values.path,
            content_ref: values.content_ref,
            base_file_version_id: values.base_file_version_id || "",
            lock_token: values.lock_token || ""
          }
        ]
      }),
    onSuccess: (response) => {
      Modal.success({
        title: "提交创建成功",
        content: (
          <pre style={{ whiteSpace: "pre-wrap" }}>
            {JSON.stringify(response.data as CommitResponse, null, 2)}
          </pre>
        )
      });
    }
  });

  return (
    <Card
      size="small"
      title={
        <>
          <GitCommit size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
          提交工作台
        </>
      }
    >
      <Form
        form={contentForm}
        layout="vertical"
        onFinish={(values) => uploadMutation.mutate(values)}
      >
        <Paragraph type="secondary">
          第一步：先上传内容对象，获取 <Text code>content_ref</Text>。
        </Paragraph>
        <Form.Item label="内容类型" name="content_type" initialValue="application/json">
          <Input />
        </Form.Item>
        <Form.Item
          label="内容"
          name="content"
          rules={[{ required: true, message: "请输入内容。" }]}
        >
          <Input.TextArea rows={5} style={{ fontFamily: "Consolas, monospace" }} />
        </Form.Item>
        <Button
          icon={<Upload size={14} />}
          htmlType="submit"
          loading={uploadMutation.isPending}
        >
          上传内容对象
        </Button>
      </Form>

      <Form
        form={commitForm}
        layout="vertical"
        onFinish={(values) => commitMutation.mutate(values)}
        style={{ marginTop: 24 }}
      >
        <Paragraph type="secondary">
          第二步：使用最新的 <Text code>content_ref</Text> 提交一次显式变更。
        </Paragraph>
        <Form.Item label="基础快照 ID" name="base_snapshot_id" rules={[{ required: true }]}>
          <Input placeholder="snap-123" />
        </Form.Item>
        <Form.Item label="提交说明" name="message" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Space style={{ display: "flex" }} align="start">
          <Form.Item
            label="作者用户"
            name="author_user"
            rules={[{ required: true }]}
            style={{ flex: 1 }}
          >
            <Input />
          </Form.Item>
          <Form.Item
            label="作者代理"
            name="author_agent"
            rules={[{ required: true }]}
            style={{ flex: 1 }}
          >
            <Input />
          </Form.Item>
        </Space>
        <Form.Item label="目标路径" name="path" rules={[{ required: true }]}>
          <Input placeholder="/workspace/..." />
        </Form.Item>
        <Form.Item label="内容引用" name="content_ref" rules={[{ required: true }]}>
          <Input placeholder={uploadedObject?.content_ref || "obj-..."} />
        </Form.Item>
        <Space style={{ display: "flex" }} align="start">
          <Form.Item label="基础文件版本 ID" name="base_file_version_id" style={{ flex: 1 }}>
            <Input />
          </Form.Item>
          <Form.Item label="锁令牌" name="lock_token" style={{ flex: 1 }}>
            <Input />
          </Form.Item>
        </Space>
        <Button type="primary" htmlType="submit" loading={commitMutation.isPending}>
          提交变更
        </Button>
      </Form>
    </Card>
  );
}