export type ApiSurface = "control" | "data" | "collection" | "admin" | "none";

export interface ConnectionConfig {
  apiBaseUrl: string;
  controlToken: string;
  dataToken: string;
  collectionToken: string;
  adminToken: string;
}

export interface ProjectRecord {
  project_id: string;
  name: string;
}

export interface PolicyVersionResponse {
  project_id: string;
  policy_version_id: string;
  status: string;
}

export interface WorkspaceTemplateInitResponse {
  template_id: string;
  snapshot_id: string;
  policy_version_id: string;
}

export interface FileEntry {
  path: string;
  entry_type: "file" | "directory";
  logical_file_id?: string;
  file_version_id?: string;
  content_ref?: string;
  snapshot_id?: string;
  children?: FileEntry[];
}

export interface FileMetadata extends FileEntry {}

export interface FileHistoryEntry {
  path: string;
  logical_file_id?: string;
  file_version_id?: string;
  content_ref?: string;
  snapshot_id?: string;
}

export interface ContentObjectResponse {
  content_ref: string;
  checksum: string;
  size: number;
  content_type: string;
}

export interface CommitOperation {
  op: "update_file";
  path: string;
  content_ref: string;
  base_file_version_id?: string;
  lock_token?: string;
}

export interface CommitRequest {
  base_snapshot_id: string;
  message: string;
  author_user: string;
  author_agent: string;
  operations: CommitOperation[];
}

export interface CommitResponse {
  result_snapshot_id: string;
  change_set_id: string;
}

export interface LockRecord {
  lock_id: string;
  path: string;
  token: string;
  expires_at: string;
}

export interface SkillSubmissionResponse {
  submission_id: string;
  accepted: boolean;
}

export interface ExceptionAclResponse {
  exception_acl_id: string;
}

export interface JobResponse {
  job_id: string;
  status: string;
  job_type: string;
}

export interface ApiErrorEnvelope {
  status?: string;
  error?: {
    code?: string;
    message?: string;
  };
  message?: string;
  base_snapshot_id?: string;
  current_snapshot_id?: string;
  project_id?: string;
}