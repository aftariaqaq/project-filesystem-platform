import { useMemo, useState } from "react";
import { usePortalState } from "../../app/portalContext";
import { useSurfaceClients } from "../../lib/api/useSurfaceClients";
import {
  createProject,
  fetchCurrentPolicyVersion,
  initializeTemplate,
  type PolicyVersionResponse
} from "./projectsApi";
import { TemplateEditor } from "./templateEditor";

const defaultTemplate = {
  version: 1,
  workspace_template: {
    name: "telecom-room-project",
    description: "Portal default template",
    defaults: {
      content_type: "mixed",
      sync_mode: "auto",
      version_policy: "snapshot",
      lock_policy: "none"
    },
    nodes: [
      {
        id: "workspace-root",
        name: "Workspace",
        path: "/workspace",
        type: "directory",
        purpose: "Root workspace directory",
        owner_roles: [],
        acl: [],
        policies: {
          content_type: "mixed",
          sync_mode: "auto",
          version_policy: "snapshot",
          lock_policy: "none"
        },
        children: [
          {
            id: "survey",
            name: "Survey",
            path: "/workspace/survey",
            type: "directory",
            purpose: "Survey data",
            owner_roles: [],
            acl: [],
            policies: {
              content_type: "structured_text",
              sync_mode: "auto",
              version_policy: "commit_dag",
              lock_policy: "none"
            },
            children: []
          }
        ]
      }
    ]
  }
};

export function ProjectsPage() {
  const clients = useSurfaceClients();
  const {
    activeProjectId,
    setActiveProjectId,
    recentProjects,
    registerProject,
    pushRequestLog
  } = usePortalState();

  const [projectId, setProjectId] = useState(activeProjectId);
  const [name, setName] = useState(activeProjectId);
  const [templateBody, setTemplateBody] = useState(() => JSON.stringify(defaultTemplate, null, 2));
  const [message, setMessage] = useState("");
  const [policy, setPolicy] = useState<PolicyVersionResponse | null>(null);

  const canAct = Boolean(clients?.control);
  const currentProjectId = activeProjectId || projectId;
  const projectChoices = useMemo(
    () => Array.from(new Set([activeProjectId, ...recentProjects].filter(Boolean))),
    [activeProjectId, recentProjects]
  );

  async function handleCreateProject(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!clients) {
      return;
    }

    const response = await createProject(clients.control, {
      project_id: projectId,
      name
    });

    setActiveProjectId(response.project_id);
    registerProject(response.project_id);
    setMessage(`项目已创建：${response.project_id}`);
    pushRequestLog({
      surface: "control",
      path: "/projects",
      status: "success",
      summary: `已创建项目 ${response.project_id}`
    });
  }

  async function handleInitializeTemplate() {
    if (!clients || !currentProjectId) {
      return;
    }

    const parsed = JSON.parse(templateBody);
    const response = await initializeTemplate(clients.control, currentProjectId, parsed);
    setMessage(`模板已初始化，snapshot：${response.snapshot_id}`);
    pushRequestLog({
      surface: "control",
      path: `/projects/${currentProjectId}/workspace-template:init`,
      status: "success",
      summary: `已初始化 ${currentProjectId} 的模板`
    });
  }

  async function handleRefreshPolicy() {
    if (!clients || !currentProjectId) {
      return;
    }

    const response = await fetchCurrentPolicyVersion(clients.control, currentProjectId);
    setPolicy(response);
    pushRequestLog({
      surface: "control",
      path: `/projects/${currentProjectId}/policy-version/current`,
      status: "success",
      summary: `已获取策略版本 ${response.policy_version_id}`
    });
  }

  return (
    <section className="projects-grid">
      <article className="panel-card">
        <p className="panel-eyebrow">项目</p>
        <h2>创建项目</h2>
        <form className="connect-form" onSubmit={handleCreateProject}>
          <label className="field" htmlFor="project-id-input">
            <span>项目 ID</span>
            <input
              id="project-id-input"
              value={projectId}
              onChange={(event) => setProjectId(event.target.value)}
            />
          </label>
          <label className="field" htmlFor="project-name-input">
            <span>名称</span>
            <input
              id="project-name-input"
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </label>
          <div className="form-actions">
            <button type="submit" disabled={!canAct || !projectId || !name}>
              创建项目
            </button>
          </div>
        </form>
        {projectChoices.length > 0 ? (
          <div className="chip-row" aria-label="最近项目">
            {projectChoices.map((choice) => (
              <button
                key={choice}
                type="button"
                className={choice === activeProjectId ? "chip chip-active" : "chip"}
                onClick={() => {
                  setActiveProjectId(choice);
                  setProjectId(choice);
                  setName(choice);
                }}
              >
                {choice}
              </button>
            ))}
          </div>
        ) : null}
      </article>

      <article className="panel-card">
        <p className="panel-eyebrow">模板</p>
        <h2>初始化工作区</h2>
        <TemplateEditor value={templateBody} onChange={setTemplateBody} />
        <div className="form-actions">
          <button type="button" disabled={!canAct || !currentProjectId} onClick={handleInitializeTemplate}>
            初始化模板
          </button>
        </div>
      </article>

      <article className="panel-card">
        <p className="panel-eyebrow">策略</p>
        <h2>当前策略版本</h2>
        <p className="panel-copy">
          当前项目：<strong>{currentProjectId || "未选择"}</strong>
        </p>
        <div className="form-actions">
          <button type="button" disabled={!canAct || !currentProjectId} onClick={handleRefreshPolicy}>
            刷新策略版本
          </button>
        </div>
        {policy ? <p className="saved-message">策略版本：{policy.policy_version_id}</p> : null}
        {message ? <p className="saved-message">{message}</p> : null}
      </article>
    </section>
  );
}