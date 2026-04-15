import type { WorkspaceTreeNode } from "./workspaceApi";

interface WorkspaceTreeProps {
  root: WorkspaceTreeNode;
  selectedPath: string;
  onSelect: (path: string) => void;
}

export function WorkspaceTree({
  root,
  selectedPath,
  onSelect
}: WorkspaceTreeProps) {
  return (
    <div className="workspace-tree" role="tree" aria-label="工作区目录树">
      <TreeBranch node={root} depth={0} selectedPath={selectedPath} onSelect={onSelect} />
    </div>
  );
}

function TreeBranch({
  node,
  depth,
  selectedPath,
  onSelect
}: {
  node: WorkspaceTreeNode;
  depth: number;
  selectedPath: string;
  onSelect: (path: string) => void;
}) {
  const name = node.path.split("/").filter(Boolean).at(-1) ?? node.path;
  const isSelected = node.path === selectedPath;

  return (
    <div className="tree-branch">
      <button
        type="button"
        className={isSelected ? "tree-node tree-node-selected" : "tree-node"}
        style={{ paddingLeft: `${depth * 18 + 14}px` }}
        onClick={() => onSelect(node.path)}
      >
        <span className="tree-node-type">{node.entry_type === "directory" ? "目录" : "文件"}</span>
        <span>{name}</span>
      </button>
      {(node.children ?? []).map((child) => (
        <TreeBranch
          key={child.path}
          node={child}
          depth={depth + 1}
          selectedPath={selectedPath}
          onSelect={onSelect}
        />
      ))}
    </div>
  );
}