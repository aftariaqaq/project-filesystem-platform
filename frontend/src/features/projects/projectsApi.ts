import type { SurfaceClient } from "../../lib/api/types";

export interface ProjectCreatePayload {
  project_id: string;
  name: string;
}

export interface ProjectResponse {
  project_id: string;
  name: string;
}

export interface TemplateInitResponse {
  template_id: string;
  snapshot_id: string;
  policy_version_id: string;
}

export interface PolicyVersionResponse {
  project_id: string;
  policy_version_id: string;
  status: string;
}

export async function createProject(client: SurfaceClient, payload: ProjectCreatePayload) {
  return client.post<ProjectResponse>("/projects", payload);
}

export async function initializeTemplate(client: SurfaceClient, projectId: string, payload: unknown) {
  return client.post<TemplateInitResponse>(`/projects/${projectId}/workspace-template:init`, payload);
}

export async function fetchCurrentPolicyVersion(client: SurfaceClient, projectId: string) {
  return client.get<PolicyVersionResponse>(`/projects/${projectId}/policy-version/current`);
}