import type { WorkspaceFileRecord, WorkspaceTreeNode } from "./workspaceApi";

interface MetadataPanelProps {
  selectedNode: WorkspaceTreeNode | null;
  fileRecord: WorkspaceFileRecord | null;
  history: WorkspaceFileRecord[];
}

export function MetadataPanel({
  selectedNode,
  fileRecord,
  history
}: MetadataPanelProps) {
  if (!selectedNode) {
    return (
      <article className="panel-card">
        <p className="panel-eyebrow">元数据</p>
        <h2>未选择节点</h2>
        <p className="panel-copy">请选择一个工作区节点，查看它的元数据和版本历史。</p>
      </article>
    );
  }

  const record = fileRecord ?? selectedNode;

  return (
    <div className="metadata-stack">
      <article className="panel-card">
        <p className="panel-eyebrow">当前节点</p>
        <h2>{selectedNode.path}</h2>
        <dl className="detail-grid">
          <div>
            <dt>节点类型</dt>
            <dd>{selectedNode.entry_type}</dd>
          </div>
          <div>
            <dt>Snapshot</dt>
            <dd>{selectedNode.snapshot_id}</dd>
          </div>
          <div>
            <dt>Logical File</dt>
            <dd>{record.logical_file_id || "无"}</dd>
          </div>
          <div>
            <dt>版本</dt>
            <dd>{record.file_version_id || "无"}</dd>
          </div>
          <div>
            <dt>Content Ref</dt>
            <dd>{record.content_ref || "无"}</dd>
          </div>
        </dl>
      </article>

      <article className="panel-card">
        <p className="panel-eyebrow">历史</p>
        <h2>文件版本</h2>
        {selectedNode.entry_type === "file" ? (
          history.length > 0 ? (
            <ul className="history-list">
              {history.map((item) => (
                <li key={item.file_version_id}>
                  <strong>{item.file_version_id}</strong>
                  <span>{item.content_ref}</span>
                </li>
              ))}
            </ul>
          ) : (
            <p className="panel-copy">这个文件暂时还没有返回历史记录。</p>
          )
        ) : (
          <p className="panel-copy">只有选中的是文件节点时，才支持查询历史。</p>
        )}
      </article>
    </div>
  );
}