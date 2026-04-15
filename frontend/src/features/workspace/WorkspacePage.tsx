import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { usePortalState } from "../../app/portalContext";
import { useSurfaceClients } from "../../lib/api/useSurfaceClients";
import { CommitStudio } from "../operations/commit/CommitStudio";
import { MetadataPanel } from "./MetadataPanel";
import { WorkspaceTree } from "./WorkspaceTree";
import {
  fetchWorkspaceFile,
  fetchWorkspaceHistory,
  fetchWorkspaceTree,
  findNodeByPath
} from "./workspaceApi";

const rootPath = "/workspace";

export function WorkspacePage() {
  const clients = useSurfaceClients();
  const {
    activeProjectId,
    selectedPath,
    setSelectedPath,
    pushRequestLog
  } = usePortalState();

  const treeQuery = useQuery({
    queryKey: ["workspace-tree", activeProjectId, rootPath],
    enabled: Boolean(clients?.data && activeProjectId),
    queryFn: async () => {
      const data = await fetchWorkspaceTree(clients!.data, activeProjectId, rootPath);
      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/files/tree`,
        status: "success",
        summary: `已加载 ${activeProjectId} 的目录树`
      });
      return data;
    }
  });

  const selectedNode = useMemo(
    () => findNodeByPath(treeQuery.data, selectedPath || rootPath),
    [selectedPath, treeQuery.data]
  );

  const fileQuery = useQuery({
    queryKey: ["workspace-file", activeProjectId, selectedNode?.path],
    enabled: Boolean(clients?.data && activeProjectId && selectedNode?.entry_type === "file"),
    queryFn: async () => {
      const data = await fetchWorkspaceFile(clients!.data, activeProjectId, selectedNode!.path);
      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/files/by-path`,
        status: "success",
        summary: `已加载 ${selectedNode!.path} 的文件元数据`
      });
      return data;
    }
  });

  const historyQuery = useQuery({
    queryKey: ["workspace-history", activeProjectId, selectedNode?.path],
    enabled: Boolean(clients?.data && activeProjectId && selectedNode?.entry_type === "file"),
    queryFn: async () => {
      const data = await fetchWorkspaceHistory(clients!.data, activeProjectId, selectedNode!.path);
      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/files/history`,
        status: "success",
        summary: `已加载 ${selectedNode!.path} 的历史记录`
      });
      return data;
    }
  });

  if (!clients?.data) {
    return (
      <section className="panel-card">
        <p className="panel-eyebrow">工作区</p>
        <h2>需要数据面 Token</h2>
        <p className="panel-copy">请先连接数据面 Token，再浏览工作区目录树。</p>
      </section>
    );
  }

  if (!activeProjectId) {
    return (
      <section className="panel-card">
        <p className="panel-eyebrow">工作区</p>
        <h2>选择项目</h2>
        <p className="panel-copy">浏览工作区目录树前，请先在项目页创建或选择一个项目。</p>
      </section>
    );
  }

  return (
    <section className="workspace-grid">
      <article className="panel-card">
        <p className="panel-eyebrow">工作区目录树</p>
        <h2>{activeProjectId}</h2>
        <p className="panel-copy">正在浏览根路径：{rootPath}</p>
        {treeQuery.isLoading ? <p className="panel-copy">正在加载目录树...</p> : null}
        {treeQuery.data ? (
          <WorkspaceTree
            root={treeQuery.data}
            selectedPath={selectedPath || rootPath}
            onSelect={setSelectedPath}
          />
        ) : null}
      </article>

      <div className="metadata-stack">
        <MetadataPanel
          selectedNode={selectedNode}
          fileRecord={fileQuery.data ?? null}
          history={historyQuery.data ?? []}
        />
        <CommitStudio
          currentSnapshotId={treeQuery.data?.snapshot_id ?? ""}
          selectedPath={selectedNode?.path ?? (selectedPath || rootPath)}
          baseFileVersionId={fileQuery.data?.file_version_id ?? selectedNode?.file_version_id ?? ""}
        />
      </div>
    </section>
  );
}