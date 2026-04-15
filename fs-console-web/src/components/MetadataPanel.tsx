import { Card, Descriptions, Empty, List, Tag } from "antd";
import { Info } from "lucide-react";
import type { FileHistoryEntry, FileMetadata } from "@/types";

interface MetadataPanelProps {
  node: FileMetadata | null;
  history: FileHistoryEntry[];
}

export default function MetadataPanel({ node, history }: MetadataPanelProps) {
  if (!node) {
    return (
      <Card
        size="small"
        title={
          <>
            <Info size={16} style={{ marginRight: 8, verticalAlign: -3 }} />
            上下文元数据
          </>
        }
      >
        <Empty description="请从工作区树中选择文件或目录。" />
      </Card>
    );
  }

  return (
    <Card
      size="small"
      title={
        <>
          <Info size={16} style={{ marginRight: 8, verticalAlign: -3 }} />
          上下文元数据
        </>
      }
    >
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="路径">{node.path}</Descriptions.Item>
        <Descriptions.Item label="节点类型">
          <Tag color={node.entry_type === "directory" ? "blue" : "green"}>
            {node.entry_type}
          </Tag>
        </Descriptions.Item>
        <Descriptions.Item label="逻辑文件 ID">
          {node.logical_file_id || "-"}
        </Descriptions.Item>
        <Descriptions.Item label="文件版本 ID">
          {node.file_version_id || "-"}
        </Descriptions.Item>
        <Descriptions.Item label="内容引用">{node.content_ref || "-"}</Descriptions.Item>
        <Descriptions.Item label="快照 ID">{node.snapshot_id || "-"}</Descriptions.Item>
      </Descriptions>

      <List
        size="small"
        header="历史版本"
        dataSource={history}
        locale={{ emptyText: "当前选中节点没有历史版本。" }}
        renderItem={(item) => (
          <List.Item>
            <div style={{ width: "100%" }}>
              <div style={{ fontFamily: "Consolas, monospace", fontSize: 12 }}>
                {item.file_version_id || "-"}
              </div>
              <div style={{ color: "#666", fontSize: 12 }}>{item.content_ref || "-"}</div>
            </div>
          </List.Item>
        )}
        style={{ marginTop: 16 }}
      />
    </Card>
  );
}