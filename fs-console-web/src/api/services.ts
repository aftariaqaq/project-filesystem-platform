import type { AxiosRequestConfig } from "axios";
import { apiClient } from "./client";
import type {
  ApiSurface,
  CommitRequest,
  ContentObjectResponse,
  ExceptionAclResponse,
  JobResponse,
  LockRecord,
  PolicyVersionResponse,
  ProjectRecord,
  SkillSubmissionResponse,
  WorkspaceTemplateInitResponse
} from "@/types";

function withSurface(surface: ApiSurface, config?: AxiosRequestConfig): AxiosRequestConfig {
  return {
    ...config,
    headers: {
      ...config?.headers,
      "X-API-Surface": surface
    }
  };
}

export const api = {
  checkHealth: () => apiClient.get<{ status: string }>("/healthz", withSurface("none")),
  createProject: (data: ProjectRecord) =>
    apiClient.post<ProjectRecord>("/projects", data, withSurface("control")),
  initWorkspaceTemplate: (projectId: string, data: unknown) =>
    apiClient.post<WorkspaceTemplateInitResponse>(
      `/projects/${projectId}/workspace-template:init`,
      data,
      withSurface("control")
    ),
  getPolicyVersion: (projectId: string) =>
    apiClient.get<PolicyVersionResponse>(
      `/projects/${projectId}/policy-version/current`,
      withSurface("control")
    ),
  createContentObject: (projectId: string, data: { content: string; content_type: string }) =>
    apiClient.post<ContentObjectResponse>(
      `/projects/${projectId}/content-objects`,
      data,
      withSurface("data")
    ),
  createCommit: (projectId: string, data: CommitRequest) =>
    apiClient.post(`/projects/${projectId}/commits`, data, withSurface("data")),
  getFileByPath: (projectId: string, path: string, snapshotId?: string) =>
    apiClient.get(`/projects/${projectId}/files/by-path`, {
      ...withSurface("data"),
      params: { path, snapshot_id: snapshotId || undefined }
    }),
  getChildren: (projectId: string, path: string, snapshotId?: string) =>
    apiClient.get(`/projects/${projectId}/files/children`, {
      ...withSurface("data"),
      params: { path, snapshot_id: snapshotId || undefined }
    }),
  getFileTree: (projectId: string, path = "/workspace", snapshotId?: string) =>
    apiClient.get(`/projects/${projectId}/files/tree`, {
      ...withSurface("data"),
      params: { path, snapshot_id: snapshotId || undefined }
    }),
  getFileHistory: (projectId: string, path: string) =>
    apiClient.get(`/projects/${projectId}/files/history`, {
      ...withSurface("data"),
      params: { path }
    }),
  batchGetLatest: (projectId: string, paths: string[]) =>
    apiClient.post(
      `/projects/${projectId}/files/batch-get-latest`,
      { paths },
      withSurface("data")
    ),
  acquireLock: (
    projectId: string,
    data: { path: string; owner_user: string; owner_agent: string }
  ) =>
    apiClient.post<LockRecord>(`/projects/${projectId}/locks`, data, withSurface("data")),
  renewLock: (projectId: string, lockId: string, token: string) =>
    apiClient.post(
      `/projects/${projectId}/locks/${lockId}/renew`,
      { token },
      withSurface("data")
    ),
  releaseLock: (projectId: string, lockId: string, token: string) =>
    apiClient.post(
      `/projects/${projectId}/locks/${lockId}/release`,
      { token },
      withSurface("data")
    ),
  submitSkill: (projectId: string, data: unknown) =>
    apiClient.post<SkillSubmissionResponse>(
      `/projects/${projectId}/skills/submissions`,
      data,
      withSurface("collection")
    ),
  forceReleaseLock: (projectId: string, lockId: string) =>
    apiClient.post(
      `/admin/projects/${projectId}/locks/${lockId}/force-release`,
      {},
      withSurface("admin")
    ),
  createExceptionAcl: (
    projectId: string,
    data: {
      path: string;
      subject_type: string;
      subject: string;
      permissions: string[];
      effect: string;
      reason: string;
    }
  ) =>
    apiClient.post<ExceptionAclResponse>(
      `/admin/projects/${projectId}/exception-acls`,
      data,
      withSurface("admin")
    ),
  getJob: (jobId: string) =>
    apiClient.get<JobResponse>(`/jobs/${jobId}`, withSurface("admin"))
};