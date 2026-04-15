import { useState } from "react";
import { Alert, Button, Card, Col, Input, Row, Space, Typography } from "antd";
import { Activity, Database } from "lucide-react";
import AdminPanel from "@/components/AdminPanel";
import CommitStudio from "@/components/CommitStudio";
import LocksPanel from "@/components/LocksPanel";
import SkillsPanel from "@/components/SkillsPanel";
import { useConfigStore } from "@/store/useConfigStore";

const { Title, Text } = Typography;

export default function OperationsPage() {
  const currentProjectId = useConfigStore((state) => state.currentProjectId);
  const setCurrentProjectId = useConfigStore((state) => state.setCurrentProjectId);
  const [projectDraft, setProjectDraft] = useState(currentProjectId);

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div>
        <Title level={4} style={{ marginTop: 0 }}>
          操作中心
        </Title>
        <Text type="secondary">
          这里集中处理提交、文件锁、技能采集和管理员操作。
        </Text>
      </div>

      <Card size="small">
        <Space wrap>
          <Text strong>
            <Database size={16} style={{ marginRight: 6, verticalAlign: -3 }} />
            项目 ID
          </Text>
          <Input
            value={projectDraft}
            onChange={(event) => setProjectDraft(event.target.value)}
            style={{ width: 320 }}
            onPressEnter={() => setCurrentProjectId(projectDraft.trim())}
          />
          <Button type="primary" onClick={() => setCurrentProjectId(projectDraft.trim())}>
            确认项目
          </Button>
        </Space>
      </Card>

      {currentProjectId ? (
        <>
          <Alert
            type="success"
            showIcon
            message={
              <Space>
                <Activity size={14} />
                当前项目：{currentProjectId}
              </Space>
            }
          />
          <Row gutter={[16, 16]}>
            <Col span={12}>
              <CommitStudio projectId={currentProjectId} />
            </Col>
            <Col span={12}>
              <LocksPanel projectId={currentProjectId} />
            </Col>
            <Col span={12}>
              <SkillsPanel projectId={currentProjectId} />
            </Col>
            <Col span={12}>
              <AdminPanel projectId={currentProjectId} />
            </Col>
          </Row>
        </>
      ) : (
        <Alert
          type="info"
          showIcon
          message="当前没有活动项目"
          description="在执行写入或管理操作前，请先在上方确认项目 ID。"
        />
      )}
    </div>
  );
}