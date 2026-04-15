import type { SurfaceClient } from "../../../lib/api/types";
import { normalizeError } from "../../../lib/errors/normalizeError";

export interface UploadedContentObject {
  content_ref: string;
  checksum: string;
  size: number;
  content_type: string;
  blob_path?: string;
}

export interface CommitOperationPayload {
  op: "update_file";
  path: string;
  content_ref: string;
  base_file_version_id: string;
  lock_token: string;
}

export interface CommitPayload {
  base_snapshot_id: string;
  message: string;
  author_user: string;
  author_agent: string;
  operations: CommitOperationPayload[];
}

export interface CommitResult {
  result_snapshot_id: string;
  change_set_id: string;
}

export interface ParsedCommitError {
  kind: "conflict" | "lock_required" | "unknown";
  message: string;
  currentSnapshotId?: string;
  path?: string;
}

export async function uploadContentObject(
  client: SurfaceClient,
  projectId: string,
  payload: {
    content: string;
    content_type: string;
  }
) {
  return client.post<UploadedContentObject>(
    `/projects/${projectId}/content-objects`,
    payload
  );
}

export async function createCommit(
  client: SurfaceClient,
  projectId: string,
  payload: CommitPayload
) {
  return client.post<CommitResult>(`/projects/${projectId}/commits`, payload);
}

export function parseCommitError(error: unknown): ParsedCommitError {
  const normalized = normalizeError("data", error);

  if (normalized.kind === "conflict") {
    return {
      kind: "conflict",
      message: normalized.message,
      currentSnapshotId: normalized.currentSnapshotId
    };
  }

  if (normalized.kind === "lock_required") {
    return {
      kind: "lock_required",
      message: normalized.message,
      path: normalized.path
    };
  }

  return {
    kind: "unknown",
    message: normalized.message
  };
}