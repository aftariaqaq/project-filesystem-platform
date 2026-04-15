import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { usePortalState } from "../../../app/portalContext";
import { useSurfaceClients } from "../../../lib/api/useSurfaceClients";
import {
  createCommit,
  parseCommitError,
  uploadContentObject
} from "./commitApi";

interface CommitStudioProps {
  currentSnapshotId: string;
  selectedPath: string;
  baseFileVersionId?: string;
  onCommitted?: (resultSnapshotId: string) => void;
}

export function CommitStudio({
  currentSnapshotId,
  selectedPath,
  baseFileVersionId = "",
  onCommitted
}: CommitStudioProps) {
  const clients = useSurfaceClients();
  const queryClient = useQueryClient();
  const { activeProjectId, pushRequestLog } = usePortalState();
  const [filePath, setFilePath] = useState(selectedPath);
  const [baseSnapshotId, setBaseSnapshotId] = useState(currentSnapshotId);
  const [content, setContent] = useState('{"site":"A"}');
  const [contentType, setContentType] = useState("application/json");
  const [message, setMessage] = useState("update workspace file");
  const [authorUser, setAuthorUser] = useState("portal.user");
  const [authorAgent, setAuthorAgent] = useState("portal.user.agent");
  const [lockToken, setLockToken] = useState("");
  const [status, setStatus] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    setFilePath(selectedPath);
  }, [selectedPath]);

  useEffect(() => {
    setBaseSnapshotId(currentSnapshotId);
  }, [currentSnapshotId]);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!clients?.data || !activeProjectId) {
      return;
    }

    setIsSubmitting(true);
    setStatus("");

    try {
      const upload = await uploadContentObject(clients.data, activeProjectId, {
        content,
        content_type: contentType
      });

      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/content-objects`,
        status: "success",
        summary: `已上传 ${upload.content_ref}`
      });

      const commit = await createCommit(clients.data, activeProjectId, {
        base_snapshot_id: baseSnapshotId,
        message,
        author_user: authorUser,
        author_agent: authorAgent,
        operations: [
          {
            op: "update_file",
            path: filePath,
            content_ref: upload.content_ref,
            base_file_version_id: baseFileVersionId,
            lock_token: lockToken
          }
        ]
      });

      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/commits`,
        status: "success",
        summary: `已创建 snapshot ${commit.result_snapshot_id}`
      });

      setStatus(`提交已创建：${commit.result_snapshot_id}`);
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: ["workspace-tree", activeProjectId]
        }),
        queryClient.invalidateQueries({
          queryKey: ["workspace-file", activeProjectId]
        }),
        queryClient.invalidateQueries({
          queryKey: ["workspace-history", activeProjectId]
        })
      ]);
      onCommitted?.(commit.result_snapshot_id);
    } catch (error) {
      const parsed = parseCommitError(error);
      pushRequestLog({
        surface: "data",
        path: `/projects/${activeProjectId}/commits`,
        status: "error",
        summary: parsed.message
      });

      if (parsed.kind === "conflict") {
        setStatus(`检测到冲突，当前 snapshot：${parsed.currentSnapshotId ?? "未知"}`);
      } else {
        setStatus(parsed.message);
      }
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <article className="panel-card">
      <p className="panel-eyebrow">提交工作台</p>
      <h2>上传并提交</h2>
      <form className="stack-form" onSubmit={handleSubmit}>
        <label className="field">
          <span>目标路径</span>
          <input value={filePath} onChange={(event) => setFilePath(event.target.value)} />
        </label>
        <label className="field">
          <span>基线 Snapshot</span>
          <input
            value={baseSnapshotId}
            onChange={(event) => setBaseSnapshotId(event.target.value)}
          />
        </label>
        <label className="field">
          <span>内容类型</span>
          <input
            value={contentType}
            onChange={(event) => setContentType(event.target.value)}
          />
        </label>
        <label className="field">
          <span>内容</span>
          <textarea
            className="template-editor long-textarea"
            value={content}
            onChange={(event) => setContent(event.target.value)}
          />
        </label>
        <label className="field">
          <span>提交说明</span>
          <input value={message} onChange={(event) => setMessage(event.target.value)} />
        </label>
        <label className="field">
          <span>提交用户</span>
          <input
            value={authorUser}
            onChange={(event) => setAuthorUser(event.target.value)}
          />
        </label>
        <label className="field">
          <span>提交代理</span>
          <input
            value={authorAgent}
            onChange={(event) => setAuthorAgent(event.target.value)}
          />
        </label>
        <label className="field">
          <span>锁 Token</span>
          <input value={lockToken} onChange={(event) => setLockToken(event.target.value)} />
        </label>
        <div className="form-actions">
          <button
            type="submit"
            disabled={
              !clients?.data ||
              !activeProjectId ||
              !filePath ||
              !baseSnapshotId ||
              !content ||
              !authorUser ||
              !authorAgent ||
              isSubmitting
            }
          >
            {isSubmitting ? "提交中..." : "上传并提交"}
          </button>
        </div>
      </form>
      {status ? <p className="saved-message">{status}</p> : null}
    </article>
  );
}