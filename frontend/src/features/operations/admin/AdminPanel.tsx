import { useEffect, useState } from "react";
import { usePortalState } from "../../../app/portalContext";
import { normalizeError } from "../../../lib/errors/normalizeError";
import { useSurfaceClients } from "../../../lib/api/useSurfaceClients";
import { createExceptionAcl, lookupJob } from "../operationsApi";

export function AdminPanel({
  projectId,
  selectedPath
}: {
  projectId: string;
  selectedPath: string;
}) {
  const clients = useSurfaceClients();
  const { pushRequestLog } = usePortalState();
  const [jobId, setJobId] = useState("");
  const [path, setPath] = useState(selectedPath);
  const [subject, setSubject] = useState("expert.wang");
  const [subjectType, setSubjectType] = useState("user");
  const [permissions, setPermissions] = useState("write");
  const [effect, setEffect] = useState("allow");
  const [reason, setReason] = useState("temporary review access");
  const [jobStatus, setJobStatus] = useState("");
  const [aclStatus, setAclStatus] = useState("");

  useEffect(() => {
    setPath(selectedPath);
  }, [selectedPath]);

  async function handleLookupJob() {
    if (!clients?.admin || !jobId) {
      return;
    }

    try {
      const job = await lookupJob(clients.admin, jobId);
      setJobStatus(`任务状态：${job.status}（${job.job_type}）`);
      pushRequestLog({
        surface: "admin",
        path: `/jobs/${jobId}`,
        status: "success",
        summary: `已查询任务 ${jobId}`
      });
    } catch (error) {
      const normalized = normalizeError("admin", error);
      setJobStatus(normalized.message);
      pushRequestLog({
        surface: "admin",
        path: `/jobs/${jobId}`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  async function handleCreateAcl() {
    if (!clients?.admin) {
      return;
    }

    try {
      const result = await createExceptionAcl(clients.admin, projectId, {
        path,
        subject_type: subjectType,
        subject,
        permissions: permissions.split(",").map((item) => item.trim()).filter(Boolean),
        effect,
        reason
      });
      setAclStatus(`例外 ACL：${result.exception_acl_id}`);
      pushRequestLog({
        surface: "admin",
        path: `/admin/projects/${projectId}/exception-acls`,
        status: "success",
        summary: `已创建例外 ACL ${result.exception_acl_id}`
      });
    } catch (error) {
      const normalized = normalizeError("admin", error);
      setAclStatus(normalized.message);
      pushRequestLog({
        surface: "admin",
        path: `/admin/projects/${projectId}/exception-acls`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  return (
    <article className="panel-card">
      <p className="panel-eyebrow">管理</p>
      <h2>任务与例外 ACL</h2>
      <div className="stack-form">
        <label className="field">
          <span>任务 ID</span>
          <input value={jobId} onChange={(event) => setJobId(event.target.value)} />
        </label>
        <div className="form-actions">
          <button type="button" onClick={handleLookupJob} disabled={!clients?.admin || !jobId}>
            查询任务
          </button>
        </div>
        <label className="field">
          <span>路径</span>
          <input value={path} onChange={(event) => setPath(event.target.value)} />
        </label>
        <label className="field">
          <span>主体</span>
          <input value={subject} onChange={(event) => setSubject(event.target.value)} />
        </label>
        <label className="field">
          <span>主体类型</span>
          <input value={subjectType} onChange={(event) => setSubjectType(event.target.value)} />
        </label>
        <label className="field">
          <span>权限</span>
          <input value={permissions} onChange={(event) => setPermissions(event.target.value)} />
        </label>
        <label className="field">
          <span>效果</span>
          <input value={effect} onChange={(event) => setEffect(event.target.value)} />
        </label>
        <label className="field">
          <span>原因</span>
          <input value={reason} onChange={(event) => setReason(event.target.value)} />
        </label>
        <div className="form-actions">
          <button type="button" onClick={handleCreateAcl} disabled={!clients?.admin}>
            创建例外 ACL
          </button>
        </div>
      </div>
      {jobStatus ? <p className="saved-message">{jobStatus}</p> : null}
      {aclStatus ? <p className="saved-message">{aclStatus}</p> : null}
    </article>
  );
}