import { Button, Card, Form, Input, Modal, Typography, message } from "antd";
import { useMutation } from "@tanstack/react-query";
import { Cpu } from "lucide-react";
import { api } from "@/api/services";

const { Paragraph } = Typography;

interface SkillsPanelProps {
  projectId: string;
}

const defaultManifest = {
  manifest_version: 1,
  local_skill_id: "sample-skill",
  skill_name: "sample-skill",
  origin_type: "local_new",
  base_skill_id: "",
  base_release_version: "",
  local_revision_hint: "tree-sha256:sample",
  package_name: "sample-skill.zip",
  package_checksum: "sha256:sample",
  package_size: 1,
  source_user: "demo.user",
  source_agent: "demo.agent",
  source_host: "localhost",
  source_local_path: "C:/skills/sample-skill",
  classification: "new_skill_candidate"
};

export default function SkillsPanel({ projectId }: SkillsPanelProps) {
  const [form] = Form.useForm();
  const submitMutation = useMutation({
    mutationFn: (payload: unknown) => api.submitSkill(projectId, payload),
    onSuccess: (response) => {
      message.success("技能提交已创建。");
      Modal.info({
        title: "技能提交结果",
        content: <pre>{JSON.stringify(response.data, null, 2)}</pre>
      });
    }
  });

  return (
    <Card
      size="small"
      title={
        <>
          <Cpu size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
          技能采集
        </>
      }
    >
      <Paragraph type="secondary">
        通过采集面提交项目侧技能清单。
      </Paragraph>
      <Form
        form={form}
        layout="vertical"
        initialValues={{ payload: JSON.stringify(defaultManifest, null, 2) }}
        onFinish={(values) => {
          try {
            submitMutation.mutate(JSON.parse(values.payload));
          } catch {
            message.error("载荷必须是合法的 JSON。");
          }
        }}
      >
        <Form.Item label="清单载荷" name="payload" rules={[{ required: true }]}>
          <Input.TextArea rows={12} style={{ fontFamily: "Consolas, monospace" }} />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={submitMutation.isPending}>
          提交技能清单
        </Button>
      </Form>
    </Card>
  );
}