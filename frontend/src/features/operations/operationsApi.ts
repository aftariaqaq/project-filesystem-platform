import type { SurfaceClient } from "../../lib/api/types";

export interface LockRecord {
  lock_id: string;
  path: string;
  token: string;
  expires_at: string;
}

export interface SkillSubmissionResult {
  submission_id: string;
  accepted: boolean;
}

export interface JobRecord {
  job_id: string;
  status: string;
  job_type: string;
}

export interface ExceptionAclResult {
  exception_acl_id: string;
}

export async function acquireLock(
  client: SurfaceClient,
  projectId: string,
  payload: {
    path: string;
    owner_user: string;
    owner_agent: string;
  }
) {
  return client.post<LockRecord>(`/projects/${projectId}/locks`, payload);
}

export async function renewLock(
  client: SurfaceClient,
  projectId: string,
  lockId: string,
  token: string
) {
  return client.post<{ renewed: boolean }>(
    `/projects/${projectId}/locks/${lockId}/renew`,
    { token }
  );
}

export async function releaseLock(
  client: SurfaceClient,
  projectId: string,
  lockId: string,
  token: string
) {
  return client.post<{ released: boolean }>(
    `/projects/${projectId}/locks/${lockId}/release`,
    { token }
  );
}

export async function forceReleaseLock(
  client: SurfaceClient,
  projectId: string,
  lockId: string
) {
  return client.post<{ released: boolean }>(
    `/admin/projects/${projectId}/locks/${lockId}/force-release`,
    {}
  );
}

export async function submitSkill(
  client: SurfaceClient,
  projectId: string,
  payload: Record<string, unknown>
) {
  return client.post<SkillSubmissionResult>(
    `/projects/${projectId}/skills/submissions`,
    payload
  );
}

export async function lookupJob(client: SurfaceClient, jobId: string) {
  return client.get<JobRecord>(`/jobs/${jobId}`);
}

export async function createExceptionAcl(
  client: SurfaceClient,
  projectId: string,
  payload: {
    path: string;
    subject_type: string;
    subject: string;
    permissions: string[];
    effect: string;
    reason: string;
  }
) {
  return client.post<ExceptionAclResult>(
    `/admin/projects/${projectId}/exception-acls`,
    payload
  );
}