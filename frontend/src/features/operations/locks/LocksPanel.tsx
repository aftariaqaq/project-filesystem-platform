import { useEffect, useState } from "react";
import { usePortalState } from "../../../app/portalContext";
import { normalizeError } from "../../../lib/errors/normalizeError";
import { useSurfaceClients } from "../../../lib/api/useSurfaceClients";
import {
  acquireLock,
  forceReleaseLock,
  releaseLock,
  renewLock,
  type LockRecord
} from "../operationsApi";

export function LocksPanel({
  projectId,
  selectedPath
}: {
  projectId: string;
  selectedPath: string;
}) {
  const clients = useSurfaceClients();
  const { pushRequestLog } = usePortalState();
  const [path, setPath] = useState(selectedPath);
  const [ownerUser, setOwnerUser] = useState("portal.user");
  const [ownerAgent, setOwnerAgent] = useState("portal.user.agent");
  const [currentLock, setCurrentLock] = useState<LockRecord | null>(null);
  const [status, setStatus] = useState("");

  useEffect(() => {
    setPath(selectedPath);
  }, [selectedPath]);

  async function handleAcquire() {
    if (!clients?.data) {
      return;
    }

    try {
      const lock = await acquireLock(clients.data, projectId, {
        path,
        owner_user: ownerUser,
        owner_agent: ownerAgent
      });
      setCurrentLock(lock);
      setStatus(`已获取锁：${lock.lock_id}`);
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks`,
        status: "success",
        summary: `已获取锁 ${lock.lock_id}`
      });
    } catch (error) {
      const normalized = normalizeError("data", error);
      setStatus(normalized.message);
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  async function handleRenew() {
    if (!clients?.data || !currentLock) {
      return;
    }

    try {
      await renewLock(clients.data, projectId, currentLock.lock_id, currentLock.token);
      setStatus("锁已续租");
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks/${currentLock.lock_id}/renew`,
        status: "success",
        summary: `已续租锁 ${currentLock.lock_id}`
      });
    } catch (error) {
      const normalized = normalizeError("data", error);
      setStatus(normalized.message);
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks/${currentLock.lock_id}/renew`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  async function handleRelease() {
    if (!clients?.data || !currentLock) {
      return;
    }

    try {
      await releaseLock(clients.data, projectId, currentLock.lock_id, currentLock.token);
      setStatus("锁已释放");
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks/${currentLock.lock_id}/release`,
        status: "success",
        summary: `已释放锁 ${currentLock.lock_id}`
      });
      setCurrentLock(null);
    } catch (error) {
      const normalized = normalizeError("data", error);
      setStatus(normalized.message);
      pushRequestLog({
        surface: "data",
        path: `/projects/${projectId}/locks/${currentLock.lock_id}/release`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  async function handleForceRelease() {
    if (!clients?.admin || !currentLock) {
      return;
    }

    try {
      await forceReleaseLock(clients.admin, projectId, currentLock.lock_id);
      setStatus("锁已强制释放");
      pushRequestLog({
        surface: "admin",
        path: `/admin/projects/${projectId}/locks/${currentLock.lock_id}/force-release`,
        status: "success",
        summary: `已强制释放锁 ${currentLock.lock_id}`
      });
      setCurrentLock(null);
    } catch (error) {
      const normalized = normalizeError("admin", error);
      setStatus(normalized.message);
      pushRequestLog({
        surface: "admin",
        path: `/admin/projects/${projectId}/locks/${currentLock.lock_id}/force-release`,
        status: "error",
        summary: normalized.message
      });
    }
  }

  return (
    <article className="panel-card">
      <p className="panel-eyebrow">文件锁</p>
      <h2>路径加锁</h2>
      <div className="stack-form">
        <label className="field">
          <span>路径</span>
          <input value={path} onChange={(event) => setPath(event.target.value)} />
        </label>
        <label className="field">
          <span>持有用户</span>
          <input value={ownerUser} onChange={(event) => setOwnerUser(event.target.value)} />
        </label>
        <label className="field">
          <span>持有代理</span>
          <input value={ownerAgent} onChange={(event) => setOwnerAgent(event.target.value)} />
        </label>
        <div className="form-actions">
          <button type="button" onClick={handleAcquire} disabled={!clients?.data || !path}>
            获取锁
          </button>
          <button type="button" onClick={handleRenew} disabled={!currentLock || !clients?.data}>
            续租锁
          </button>
          <button type="button" onClick={handleRelease} disabled={!currentLock || !clients?.data}>
            释放锁
          </button>
          <button type="button" onClick={handleForceRelease} disabled={!currentLock || !clients?.admin}>
            强制释放
          </button>
        </div>
      </div>
      {currentLock ? (
        <dl className="detail-grid compact-detail-grid">
          <div>
            <dt>锁 ID</dt>
            <dd>{currentLock.lock_id}</dd>
          </div>
          <div>
            <dt>Token</dt>
            <dd>{currentLock.token}</dd>
          </div>
        </dl>
      ) : null}
      {status ? <p className="saved-message">{status}</p> : null}
    </article>
  );
}