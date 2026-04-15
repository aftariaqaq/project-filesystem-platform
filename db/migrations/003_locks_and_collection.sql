create table if not exists file_locks (
  lock_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  path text not null,
  owner_user text not null,
  owner_agent text not null,
  token text not null,
  mode text not null default 'exclusive',
  status text not null default 'active',
  acquired_at timestamptz not null default now(),
  expires_at timestamptz not null,
  released_at timestamptz,
  reason text not null default ''
);

create unique index if not exists idx_file_locks_active_path on file_locks (project_id, path) where status = 'active';

create table if not exists skill_submissions (
  submission_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  local_skill_id text not null,
  skill_name text not null,
  local_revision_hint text not null,
  duplicate_key text not null,
  manifest_body jsonb not null,
  package_ref text not null default '',
  accepted boolean not null default true,
  created_at timestamptz not null default now(),
  unique (project_id, duplicate_key)
);

create table if not exists skill_indexes (
  index_key text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  index_name text not null,
  index_body jsonb not null default '{}'::jsonb,
  updated_at timestamptz not null default now()
);

create table if not exists collection_reports (
  report_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  report_type text not null,
  report_body jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);