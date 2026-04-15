import { usePortalState } from "../../app/portalContext";
import { AdminPanel } from "./admin/AdminPanel";
import { LocksPanel } from "./locks/LocksPanel";
import { SkillsPanel } from "./skills/SkillsPanel";

export function OperationsPage() {
  const { activeProjectId, selectedPath } = usePortalState();

  if (!activeProjectId) {
    return (
      <section className="panel-card">
        <p className="panel-eyebrow">运维</p>
        <h2>选择项目</h2>
        <p className="panel-copy">执行锁、技能或管理操作前，请先选择一个当前项目。</p>
      </section>
    );
  }

  return (
    <section className="operations-grid">
      <LocksPanel projectId={activeProjectId} selectedPath={selectedPath} />
      <SkillsPanel projectId={activeProjectId} />
      <AdminPanel projectId={activeProjectId} selectedPath={selectedPath} />
    </section>
  );
}