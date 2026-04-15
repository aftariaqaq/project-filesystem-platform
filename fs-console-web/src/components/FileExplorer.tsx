import { useMemo } from "react";
import { Empty, Spin, Tree } from "antd";
import { useQuery } from "@tanstack/react-query";
import { FileText, FolderClosed, FolderOpen } from "lucide-react";
import { api } from "@/api/services";
import type { FileEntry } from "@/types";

interface FileExplorerProps {
  projectId: string;
  selectedPath: string;
  onSelectNode: (node: FileEntry) => void;
}

type TreeNode = {
  key: string;
  title: string;
  icon: React.ReactNode;
  children?: TreeNode[];
  raw: FileEntry;
};

function toTreeNodes(entry: FileEntry): TreeNode {
  const title = entry.path.split("/").filter(Boolean).slice(-1)[0] || "workspace";
  return {
    key: entry.path,
    title,
    icon:
      entry.entry_type === "directory" ? (
        <FolderClosed size={16} color="#1677ff" />
      ) : (
        <FileText size={16} color="#52c41a" />
      ),
    children: entry.children?.map(toTreeNodes),
    raw: entry
  };
}

export default function FileExplorer({
  projectId,
  selectedPath,
  onSelectNode
}: FileExplorerProps) {
  const treeQuery = useQuery({
    queryKey: ["workspace-tree", projectId],
    queryFn: async () => {
      const response = await api.getFileTree(projectId, "/workspace");
      return response.data as FileEntry;
    },
    enabled: Boolean(projectId)
  });

  const treeData = useMemo(() => {
    if (!treeQuery.data) {
      return [];
    }
    return [toTreeNodes(treeQuery.data)];
  }, [treeQuery.data]);

  const expandedKeys = useMemo(() => {
    const parts = selectedPath.split("/").filter(Boolean);
    const keys: string[] = [];
    let current = "";
    for (const part of parts) {
      current += `/${part}`;
      keys.push(current);
    }
    return keys;
  }, [selectedPath]);

  if (!projectId) {
    return <Empty description="请选择项目后再加载工作区树。" />;
  }

  if (treeQuery.isLoading) {
    return <Spin tip="正在加载工作区树..." />;
  }

  if (!treeData.length) {
    return <Empty description="当前没有可用的工作区树。" />;
  }

  return (
    <Tree
      showIcon
      blockNode
      selectedKeys={selectedPath ? [selectedPath] : []}
      expandedKeys={expandedKeys}
      switcherIcon={({ expanded }) =>
        expanded ? (
          <FolderOpen size={16} color="#1677ff" />
        ) : (
          <FolderClosed size={16} color="#1677ff" />
        )
      }
      treeData={treeData}
      onSelect={(_, info) => {
        const raw = (info.node as TreeNode).raw;
        if (raw) {
          onSelectNode(raw);
        }
      }}
    />
  );
}