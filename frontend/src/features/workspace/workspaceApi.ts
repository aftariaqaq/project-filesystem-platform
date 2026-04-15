import type { SurfaceClient } from "../../lib/api/types";

export interface WorkspaceTreeNode {
  path: string;
  entry_type: "directory" | "file";
  logical_file_id?: string;
  file_version_id?: string;
  content_ref?: string;
  snapshot_id: string;
  children?: WorkspaceTreeNode[];
}

export interface WorkspaceFileRecord {
  path: string;
  logical_file_id: string;
  file_version_id: string;
  content_ref: string;
  snapshot_id: string;
}

export async function fetchWorkspaceTree(
  client: SurfaceClient,
  projectId: string,
  rootPath: string
) {
  return client.get<WorkspaceTreeNode>(
    `/projects/${projectId}/files/tree?path=${encodeURIComponent(rootPath)}`
  );
}

export async function fetchWorkspaceFile(
  client: SurfaceClient,
  projectId: string,
  filePath: string
) {
  return client.get<WorkspaceFileRecord>(
    `/projects/${projectId}/files/by-path?path=${encodeURIComponent(filePath)}`
  );
}

export async function fetchWorkspaceHistory(
  client: SurfaceClient,
  projectId: string,
  filePath: string
) {
  return client.get<WorkspaceFileRecord[]>(
    `/projects/${projectId}/files/history?path=${encodeURIComponent(filePath)}`
  );
}

export function findNodeByPath(
  root: WorkspaceTreeNode | undefined,
  targetPath: string
): WorkspaceTreeNode | null {
  if (!root) {
    return null;
  }

  if (root.path === targetPath) {
    return root;
  }

  for (const child of root.children ?? []) {
    const match = findNodeByPath(child, targetPath);
    if (match) {
      return match;
    }
  }

  return null;
}