import { usePortalState } from "../../app/portalContext";

export function RequestConsole() {
  const { requestLog } = usePortalState();

  function getStatusLabel(status: "success" | "error") {
    return status === "success" ? "成功" : "失败";
  }

  return (
    <section className="panel-card">
      <p className="panel-eyebrow">请求</p>
      <h2>最近流量</h2>
      {requestLog.length === 0 ? (
        <p className="panel-copy">暂时还没有记录任何请求。</p>
      ) : (
        <ul className="request-list">
          {requestLog.map((entry) => (
            <li key={entry.id} className="request-item">
              <div className="request-meta">
                <span className={entry.status === "success" ? "request-status request-status-success" : "request-status request-status-error"}>
                  {getStatusLabel(entry.status)}
                </span>
                <span className="request-surface">{entry.surface}</span>
              </div>
              <strong>{entry.path}</strong>
              <span>{entry.summary}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}