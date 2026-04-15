create table if not exists content_objects (
  content_ref text primary key,
  checksum text not null,
  content_type text not null default 'application/octet-stream',
  size_bytes bigint not null default 0,
  blob_path text not null default '',
  created_at timestamptz not null default now(),
  unique (checksum, size_bytes)
);

create table if not exists logical_files (
  logical_file_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  current_path_hint text not null,
  status text not null default 'active',
  created_at timestamptz not null default now(),
  created_by_user text not null default 'system',
  created_by_agent text not null default 'system'
);

create table if not exists file_versions (
  file_version_id text primary key,
  logical_file_id text not null references logical_files(logical_file_id) on delete cascade,
  parent_file_version_id text,
  content_ref text references content_objects(content_ref),
  checksum text not null default '',
  content_type text not null default 'application/octet-stream',
  size_bytes bigint not null default 0,
  version_index integer not null,
  created_at timestamptz not null default now(),
  created_by_user text not null default 'system',
  created_by_agent text not null default 'system',
  change_set_id text
);

create table if not exists workspace_snapshots (
  snapshot_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  parent_snapshot_id text,
  root_tree_ref text not null default '',
  policy_version_id text,
  created_at timestamptz not null default now(),
  created_by_user text not null default 'system',
  created_by_agent text not null default 'system',
  change_set_id text
);

create table if not exists change_sets (
  change_set_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  base_snapshot_id text,
  result_snapshot_id text,
  author_user text not null default 'system',
  author_agent text not null default 'system',
  message text not null default '',
  operations jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);

create table if not exists path_nodes (
  path_node_id bigserial primary key,
  snapshot_id text not null references workspace_snapshots(snapshot_id) on delete cascade,
  path text not null,
  parent_path text,
  entry_type text not null,
  logical_file_id text,
  file_version_id text,
  acl jsonb not null default '[]'::jsonb,
  effective_policy jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  unique (snapshot_id, path)
);

create index if not exists idx_logical_files_project_path on logical_files (project_id, current_path_hint);
create index if not exists idx_workspace_snapshots_project_created_at on workspace_snapshots (project_id, created_at desc);
create index if not exists idx_path_nodes_snapshot_parent on path_nodes (snapshot_id, parent_path);