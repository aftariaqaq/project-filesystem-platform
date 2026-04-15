create table if not exists projects (
  project_id text primary key,
  name text not null,
  created_at timestamptz not null default now()
);

create table if not exists workspace_templates (
  template_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  template_name text not null,
  template_body jsonb not null,
  created_at timestamptz not null default now()
);

create table if not exists policy_versions (
  policy_version_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  base_policy_version_id text,
  status text not null,
  snapshot jsonb not null default '{}'::jsonb,
  effective_from timestamptz,
  created_by text not null default 'system',
  created_at timestamptz not null default now()
);

create table if not exists policy_change_requests (
  change_request_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  base_policy_version_id text,
  status text not null,
  patch_body jsonb not null,
  title text not null,
  reason text not null default '',
  created_by_user text not null default 'system',
  created_by_agent text not null default 'system',
  created_at timestamptz not null default now()
);

create table if not exists policy_review_records (
  review_id text primary key,
  change_request_id text not null references policy_change_requests(change_request_id) on delete cascade,
  reviewer_user text not null,
  decision text not null,
  comment text not null default '',
  reviewed_at timestamptz not null default now()
);

create table if not exists project_heads (
  project_id text primary key references projects(project_id) on delete cascade,
  current_snapshot_id text,
  current_policy_version_id text,
  updated_at timestamptz not null default now()
);