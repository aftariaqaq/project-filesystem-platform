import { usePortalState } from "../../app/portalContext";
import { RequestConsole } from "../requests/RequestConsole";

export function ContextPanel() {
  const { connectionProfile, activeProjectId, selectedPath } = usePortalState();

  return (
    <aside className="context-panel">
      <section className="panel-card">
        <p className="panel-eyebrow">连接</p>
        <h2>当前端点</h2>
        <p className="endpoint">{connectionProfile?.baseUrl ?? "未连接"}</p>
      </section>
      <section className="panel-card">
        <p className="panel-eyebrow">上下文</p>
        <dl className="context-list">
          <div>
            <dt>项目</dt>
            <dd>{activeProjectId || "未选择项目"}</dd>
          </div>
          <div>
            <dt>路径</dt>
            <dd>{selectedPath || "/workspace"}</dd>
          </div>
        </dl>
      </section>
      <RequestConsole />
    </aside>
  );
}