import { useState } from "react";
import { usePortalState } from "../../../app/portalContext";
import { normalizeError } from "../../../lib/errors/normalizeError";
import { useSurfaceClients } from "../../../lib/api/useSurfaceClients";
import { submitSkill } from "../operationsApi";

export function SkillsPanel({ projectId }: { projectId: string }) {
  const clients = useSurfaceClients();
  const { pushRequestLog } = usePortalState();
  const [localSkillId, setLocalSkillId] = useState("rack-layout-helper");
  const [skillName, setSkillName] = useState("rack-layout-helper");
  const [revisionHint, setRevisionHint] = useState("tree-sha256:portal");
  const [packageName, setPackageName] = useState("rack-layout-helper.zip");
  const [sourceLocalPath, setSourceLocalPath] = useState("/opt/codex/skills/rack-layout-helper");
  const [status, setStatus] = useState("");

  async function handleSubmit() {
    if (!clients?.collection) {
      return;
    }

    try {
      const result = await submitSkill(clients.collection, projectId, {
        manifest_version: 1,
        local_skill_id: localSkillId,
        skill_name: skillName,
        origin_type: "local_new",
        base_skill_id: "",
        base_release_version: "",
        local_revision_hint: revisionHint,
        package_name: packageName,
        package_checksum: "sha256:portal",
        package_size: 1024,
        source_user: "portal.user",
        source_agent: "portal.user.agent",
        source_host: "portal-host",
        source_local_path: sourceLocalPath,
        classification: "new_skill_candidate"
      });

      setStatus(`提交记录：${result.submission_id}（${result.accepted ? "已接收" : "重复"}）`);
      pushRequestLog({
        surface: "collection",
        path: `/projects/${projectId}/skills/submissions`,
        status: "success",
        summary: `已提交技能 ${localSkillId}`
      });
    } catch (error) {
      const normalized = normalizeError("collection", error);
      setStatus(normalized.message);
      pushRequestLog({
        surface: "collection",
        path: `/projects/${projectId}/skills/submissions`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  return (
    <article className="panel-card">
      <p className="panel-eyebrow">技能</p>
      <h2>项目侧技能收集</h2>
      <div className="stack-form">
        <label className="field">
          <span>本地技能 ID</span>
          <input value={localSkillId} onChange={(event) => setLocalSkillId(event.target.value)} />
        </label>
        <label className="field">
          <span>技能名称</span>
          <input value={skillName} onChange={(event) => setSkillName(event.target.value)} />
        </label>
        <label className="field">
          <span>修订提示</span>
          <input value={revisionHint} onChange={(event) => setRevisionHint(event.target.value)} />
        </label>
        <label className="field">
          <span>包名</span>
          <input value={packageName} onChange={(event) => setPackageName(event.target.value)} />
        </label>
        <label className="field">
          <span>来源本地路径</span>
          <input
            value={sourceLocalPath}
            onChange={(event) => setSourceLocalPath(event.target.value)}
          />
        </label>
        <div className="form-actions">
          <button type="button" onClick={handleSubmit} disabled={!clients?.collection}>
            提交技能
          </button>
        </div>
      </div>
      {status ? <p className="saved-message">{status}</p> : null}
    </article>
  );
}