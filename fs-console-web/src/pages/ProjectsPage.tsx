import { useState } from "react";
import { Button, Card, Divider, Form, Input, Modal, Space, Typography, message } from "antd";
import { useMutation } from "@tanstack/react-query";
import { FileCode2, FolderPlus, ShieldCheck } from "lucide-react";
import { api } from "@/api/services";
import { useConfigStore } from "@/store/useConfigStore";

const { Title, Paragraph } = Typography;

const defaultTemplate = {
  version: 1,
  workspace_template: {
    name: "default-template",
    description: "Initial workspace template",
    defaults: {
      content_type: "mixed",
      sync_mode: "auto",
      version_policy: "snapshot",
      lock_policy: "none"
    },
    nodes: [
      {
        id: "docs",
        name: "docs",
        path: "/workspace/docs",
        type: "directory",
        purpose: "project docs",
        owner_roles: ["editor"],
        acl: [],
        policies: {
          content_type: "mixed",
          sync_mode: "auto",
          version_policy: "snapshot",
          lock_policy: "none"
        },
        children: []
      }
    ]
  }
};

export default function ProjectsPage() {
  const [createForm] = Form.useForm();
  const [initForm] = Form.useForm();
  const [policyForm] = Form.useForm();
  const setCurrentProjectId = useConfigStore((state) => state.setCurrentProjectId);
  const [lastProjectId, setLastProjectId] = useState("");

  const createMutation = useMutation({
    mutationFn: (values: { project_id: string; name: string }) => api.createProject(values),
    onSuccess: (response) => {
      const projectId = response.data.project_id;
      setLastProjectId(projectId);
      setCurrentProjectId(projectId);
      initForm.setFieldValue("project_id", projectId);
      policyForm.setFieldValue("project_id", projectId);
      message.success("项目已创建。");
      Modal.info({
        title: "创建项目结果",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      });
    }
  });

  const initMutation = useMutation({
    mutationFn: (values: { project_id: string; payload: string }) =>
      api.initWorkspaceTemplate(values.project_id, JSON.parse(values.payload)),
    onSuccess: (response, values) => {
      setCurrentProjectId(values.project_id);
      message.success("工作区模板已初始化。");
      Modal.success({
        title: "模板初始化结果",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      });
    }
  });

  const policyMutation = useMutation({
    mutationFn: (projectId: string) => api.getPolicyVersion(projectId),
    onSuccess: (response, projectId) => {
      setCurrentProjectId(projectId);
      Modal.info({
        title: "当前策略版本",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      });
    }
  });

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 24, maxWidth: 1100 }}>
      <div>
        <Title level={4} style={{ marginTop: 0 }}>
          项目管理
        </Title>
        <Paragraph type="secondary">
          创建项目、初始化工作区模板，并查看当前生效的策略版本。
        </Paragraph>
      </div>

      <Card
        title={
          <>
            <FolderPlus size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
            创建项目
          </>
        }
      >
        <Form form={createForm} layout="vertical" onFinish={(values) => createMutation.mutate(values)}>
          <Space style={{ display: "flex" }} align="start">
            <Form.Item label="项目 ID" name="project_id" rules={[{ required: true }]} style={{ flex: 1 }}>
              <Input placeholder="demo-project" />
            </Form.Item>
            <Form.Item label="项目名称" name="name" rules={[{ required: true }]} style={{ flex: 1 }}>
              <Input placeholder="demo-project" />
            </Form.Item>
          </Space>
          <Button type="primary" htmlType="submit" loading={createMutation.isPending}>
            创建项目
          </Button>
        </Form>
      </Card>

      <Divider style={{ margin: 0 }} />

      <Card
        title={
          <>
            <FileCode2 size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
            初始化工作区模板
          </>
        }
        extra={lastProjectId ? `最近项目：${lastProjectId}` : undefined}
      >
        <Form
          form={initForm}
          layout="vertical"
          initialValues={{ payload: JSON.stringify(defaultTemplate, null, 2) }}
          onFinish={(values) => initMutation.mutate(values)}
        >
          <Form.Item label="项目 ID" name="project_id" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item label="模板载荷" name="payload" rules={[{ required: true }]}>
            <Input.TextArea rows={14} style={{ fontFamily: "Consolas, monospace" }} />
          </Form.Item>
          <Button type="primary" htmlType="submit" loading={initMutation.isPending}>
            初始化模板
          </Button>
        </Form>
      </Card>

      <Divider style={{ margin: 0 }} />

      <Card
        title={
          <>
            <ShieldCheck size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
            当前策略版本
          </>
        }
      >
        <Form
          form={policyForm}
          layout="inline"
          onFinish={(values) => policyMutation.mutate(values.project_id)}
        >
          <Form.Item label="项目 ID" name="project_id" rules={[{ required: true }]}>
            <Input style={{ width: 320 }} />
          </Form.Item>
          <Button htmlType="submit" loading={policyMutation.isPending}>
            获取策略版本
          </Button>
        </Form>
      </Card>
    </div>
  );
}