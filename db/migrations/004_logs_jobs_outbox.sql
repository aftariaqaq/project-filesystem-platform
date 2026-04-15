create table if not exists log_runs (
  run_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  run_type text not null,
  status text not null,
  manifest_body jsonb not null default '{}'::jsonb,
  summary_markdown text not null default '',
  created_at timestamptz not null default now(),
  finished_at timestamptz
);

create table if not exists log_indexes (
  index_key text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  index_name text not null,
  index_body jsonb not null default '{}'::jsonb,
  updated_at timestamptz not null default now()
);

create table if not exists jobs (
  job_id text primary key,
  project_id text,
  job_type text not null,
  status text not null,
  progress integer not null default 0,
  result_ref text,
  error_text text,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists outbox_events (
  event_id text primary key,
  project_id text,
  event_type text not null,
  payload_json jsonb not null default '{}'::jsonb,
  status text not null default 'pending',
  attempt_count integer not null default 0,
  available_at timestamptz not null default now(),
  created_at timestamptz not null default now(),
  processed_at timestamptz
);

create table if not exists exception_acls (
  exception_acl_id text primary key,
  project_id text not null references projects(project_id) on delete cascade,
  path text not null,
  subject_type text not null,
  subject text not null,
  permissions text[] not null default '{}',
  effect text not null,
  reason text not null default '',
  expires_at timestamptz,
  created_at timestamptz not null default now()
);

create index if not exists idx_outbox_events_status_available_at on outbox_events (status, available_at);
create index if not exists idx_jobs_project_created_at on jobs (project_id, created_at desc);