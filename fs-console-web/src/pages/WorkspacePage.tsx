import { useMemo, useState } from "react";
import { Alert, Breadcrumb, Button, Card, Input, Space, Typography } from "antd";
import { useQuery } from "@tanstack/react-query";
import { Database, FolderTree } from "lucide-react";
import FileExplorer from "@/components/FileExplorer";
import MetadataPanel from "@/components/MetadataPanel";
import RequestConsole from "@/components/RequestConsole";
import { api } from "@/api/services";
import { useConfigStore } from "@/store/useConfigStore";
import type { FileEntry, FileHistoryEntry, FileMetadata } from "@/types";

const { Text, Title } = Typography;

export default function WorkspacePage() {
  const currentProjectId = useConfigStore((state) => state.currentProjectId);
  const setCurrentProjectId = useConfigStore((state) => state.setCurrentProjectId);
  const selectedPath = useConfigStore((state) => state.selectedPath);
  const setSelectedPath = useConfigStore((state) => state.setSelectedPath);
  const [projectDraft, setProjectDraft] = useState(currentProjectId);
  const [selectedNode, setSelectedNode] = useState<FileEntry | null>(null);

  const metadataQuery = useQuery({
    queryKey: ["file-by-path", currentProjectId, selectedPath],
    queryFn: async () => {
      const response = await api.getFileByPath(currentProjectId, selectedPath);
      return response.data as FileMetadata;
    },
    enabled: Boolean(currentProjectId && selectedPath && selectedNode?.entry_type === "file")
  });

  const historyQuery = useQuery({
    queryKey: ["file-history", currentProjectId, selectedPath],
    queryFn: async () => {
      const response = await api.getFileHistory(currentProjectId, selectedPath);
      return response.data as FileHistoryEntry[];
    },
    enabled: Boolean(currentProjectId && selectedPath && selectedNode?.entry_type === "file")
  });

  const effectiveNode = useMemo<FileMetadata | null>(() => {
    if (metadataQuery.data) {
      return metadataQuery.data;
    }
    return selectedNode as FileMetadata | null;
  }, [metadataQuery.data, selectedNode]);

  const breadcrumbItems = useMemo(() => {
    const parts = (selectedPath || "/workspace").split("/").filter(Boolean);
    return parts.map((part) => ({ title: part }));
  }, [selectedPath]);

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16, height: "100%" }}>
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
            placeholder="请输入项目 ID"
            onPressEnter={() => setCurrentProjectId(projectDraft.trim())}
          />
          <Button type="primary" onClick={() => setCurrentProjectId(projectDraft.trim())}>
            载入工作区
          </Button>
        </Space>
      </Card>

      <div style={{ display: "grid", gridTemplateColumns: "320px 1fr 360px", gap: 16, flex: 1 }}>
        <Card
          size="small"
          title={
            <>
              <FolderTree size={18} style={{ marginRight: 8, verticalAlign: -3 }} />
              工作区树
            </>
          }
          styles={{ body: { overflow: "auto", height: "calc(100vh - 260px)" } }}
        >
          <FileExplorer
            projectId={currentProjectId}
            selectedPath={selectedPath}
            onSelectNode={(node) => {
              setSelectedNode(node);
              setSelectedPath(node.path);
            }}
          />
        </Card>

        <Card size="small" styles={{ body: { minHeight: "calc(100vh - 260px)" } }}>
          {!currentProjectId ? (
            <Alert
              type="info"
              showIcon
              message="尚未选择项目"
              description="请先在上方输入项目 ID 并载入工作区。"
            />
          ) : (
            <>
              <Breadcrumb items={breadcrumbItems} />
              <Title level={5} style={{ marginTop: 16 }}>
                工作区浏览器
              </Title>
              <Text type="secondary">
                浏览目录树、查看元数据；涉及写操作时请前往操作中心。
              </Text>

              {selectedNode ? (
                <div style={{ marginTop: 24 }}>
                  <Alert
                    type="success"
                    showIcon
                    message={`当前选中 ${selectedNode.entry_type === "directory" ? "目录" : "文件"}：${selectedNode.path}`}
                    description="当前后端只暴露元数据和历史，不支持文件正文预览。"
                  />
                </div>
              ) : (
                <div style={{ marginTop: 24 }}>
                  <Alert
                    type="info"
                    showIcon
                    message="尚未选择节点"
                    description="请从左侧目录树中选择文件或目录。"
                  />
                </div>
              )}
            </>
          )}
        </Card>

        <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <MetadataPanel node={effectiveNode} history={historyQuery.data || []} />
          <RequestConsole
            title="工作区数据"
            data={metadataQuery.data || selectedNode || historyQuery.data || null}
          />
        </div>
      </div>
    </div>
  );
}