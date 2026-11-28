-- +goose Up
-- Roster and access ---------------------------------------------------------
CREATE TABLE IF NOT EXISTS members (
  user_id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  email TEXT,
  initials TEXT,
  workspace_role TEXT NOT NULL,
  status TEXT NOT NULL,
  joined_at INTEGER
);

CREATE TABLE IF NOT EXISTS devices (
  device_id TEXT PRIMARY KEY,
  user_id TEXT,
  agent_id TEXT,
  sign_pub BLOB NOT NULL,
  box_pub BLOB NOT NULL,
  name TEXT,
  platform TEXT,
  revoked_at INTEGER,
  last_seen INTEGER
);

CREATE TABLE IF NOT EXISTS folders (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT,
  owner_id TEXT NOT NULL,
  storage TEXT NOT NULL DEFAULT 'on_demand',
  key_epoch INTEGER NOT NULL DEFAULT 1,
  deleted_at INTEGER,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS folder_access (
  folder_id TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  actor_type TEXT NOT NULL,
  role TEXT NOT NULL,
  path_prefix TEXT NOT NULL DEFAULT '',
  hlc INTEGER NOT NULL,
  PRIMARY KEY (folder_id, actor_id, path_prefix)
);

CREATE TABLE IF NOT EXISTS keys (
  scope TEXT NOT NULL,
  epoch INTEGER NOT NULL,
  wrapped BLOB NOT NULL,
  PRIMARY KEY (scope, epoch)
);

-- Files ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS files (
  id TEXT PRIMARY KEY,
  folder_id TEXT NOT NULL,
  path TEXT NOT NULL,
  kind TEXT NOT NULL,
  owner_id TEXT NOT NULL,
  head_version TEXT,
  status TEXT NOT NULL DEFAULT 'current',
  pinned INTEGER NOT NULL DEFAULT 0,
  deleted_at INTEGER,
  hlc INTEGER NOT NULL,
  UNIQUE (folder_id, path)
);

CREATE TABLE IF NOT EXISTS versions (
  id TEXT PRIMARY KEY,
  file_id TEXT NOT NULL,
  parent_ids TEXT NOT NULL,
  content_hash BLOB NOT NULL,
  size_bytes INTEGER NOT NULL,
  author_id TEXT NOT NULL,
  author_type TEXT NOT NULL,
  branch_id TEXT,
  note TEXT,
  created_at INTEGER NOT NULL,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS version_chunks (
  version_id TEXT NOT NULL,
  seq INTEGER NOT NULL,
  chunk_hash BLOB NOT NULL,
  offset INTEGER NOT NULL,
  length INTEGER NOT NULL,
  PRIMARY KEY (version_id, seq)
);

CREATE TABLE IF NOT EXISTS chunks (
  hash BLOB PRIMARY KEY,
  size INTEGER NOT NULL,
  local INTEGER NOT NULL,
  remote_state TEXT NOT NULL DEFAULT 'none',
  refcount INTEGER NOT NULL DEFAULT 0,
  last_used INTEGER
);

CREATE TABLE IF NOT EXISTS dependencies (
  output_version TEXT NOT NULL,
  source_file TEXT NOT NULL,
  source_version TEXT NOT NULL,
  how TEXT NOT NULL,
  PRIMARY KEY (output_version, source_file)
);

-- Work ----------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS assignments (
  id TEXT PRIMARY KEY,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  assigned_by TEXT NOT NULL,
  assignee_id TEXT NOT NULL,
  assignee_type TEXT NOT NULL,
  status TEXT NOT NULL,
  instructions_enc BLOB,
  due_at INTEGER,
  run_id TEXT,
  branch_id TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS branches (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  agent_id TEXT,
  assignment_id TEXT,
  task TEXT,
  folder_id TEXT NOT NULL,
  base_snapshot TEXT NOT NULL,
  status TEXT NOT NULL,
  written_bytes INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS branch_entries (
  branch_id TEXT NOT NULL,
  path TEXT NOT NULL,
  version_id TEXT,
  base_version_id TEXT,
  PRIMARY KEY (branch_id, path)
);

CREATE TABLE IF NOT EXISTS agents (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  handle TEXT NOT NULL UNIQUE,
  tool TEXT NOT NULL,
  connection TEXT NOT NULL,
  created_by TEXT NOT NULL,
  disconnected_at INTEGER,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS agent_tokens (
  token_hash BLOB PRIMARY KEY,
  agent_id TEXT NOT NULL,
  scopes TEXT NOT NULL,
  expires_at INTEGER,
  revoked_at INTEGER,
  last_used INTEGER
);

CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY,
  assignment_id TEXT,
  runner TEXT NOT NULL,
  branch_id TEXT,
  acp_session TEXT,
  status TEXT NOT NULL,
  started_at INTEGER,
  ended_at INTEGER,
  summary TEXT
);

-- Docs ----------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS docs (
  id TEXT PRIMARY KEY,
  folder_id TEXT NOT NULL,
  title TEXT NOT NULL,
  md_path TEXT NOT NULL,
  md_hash BLOB,
  created_by TEXT NOT NULL,
  deleted_at INTEGER,
  updated_at INTEGER NOT NULL,
  hlc INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS doc_updates (
  doc_id TEXT NOT NULL,
  origin_device TEXT NOT NULL,
  origin_seq INTEGER NOT NULL,
  actor_id TEXT NOT NULL,
  update_bin BLOB NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (doc_id, origin_device, origin_seq)
);

CREATE TABLE IF NOT EXISTS doc_snapshots (
  doc_id TEXT NOT NULL,
  version INTEGER NOT NULL,
  state_bin BLOB NOT NULL,
  state_vector BLOB NOT NULL,
  label TEXT,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (doc_id, version)
);

-- Sync ----------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS ops (
  origin_device TEXT NOT NULL,
  origin_seq INTEGER NOT NULL,
  op_id TEXT NOT NULL UNIQUE,
  scope TEXT NOT NULL,
  entity TEXT NOT NULL,
  entity_id TEXT NOT NULL,
  hlc INTEGER NOT NULL,
  envelope BLOB NOT NULL,
  relay_seq INTEGER,
  applied INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (origin_device, origin_seq)
);

CREATE TABLE IF NOT EXISTS sync_state (
  k TEXT PRIMARY KEY,
  v BLOB
);

CREATE TABLE IF NOT EXISTS transfers (
  id TEXT PRIMARY KEY,
  version_id TEXT NOT NULL,
  direction TEXT NOT NULL,
  bytes_total INTEGER NOT NULL,
  bytes_done INTEGER NOT NULL DEFAULT 0,
  have_bitmap BLOB,
  paused INTEGER NOT NULL DEFAULT 0,
  state TEXT NOT NULL,
  source_stats TEXT,
  created_at INTEGER NOT NULL,
  finished_at INTEGER
);

-- Records -------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_log (
  id TEXT PRIMARY KEY,
  at INTEGER NOT NULL,
  actor_id TEXT NOT NULL,
  actor_type TEXT NOT NULL,
  action TEXT NOT NULL,
  target TEXT NOT NULL,
  version_hash TEXT,
  detail TEXT,
  prev_hash BLOB NOT NULL,
  hash BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS notifications (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  title TEXT NOT NULL,
  body TEXT,
  link TEXT,
  tone TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  read_at INTEGER
);

CREATE TABLE IF NOT EXISTS activity (
  id TEXT PRIMARY KEY,
  at INTEGER NOT NULL,
  actor_id TEXT,
  actor_type TEXT,
  verb TEXT NOT NULL,
  target TEXT NOT NULL,
  size_bytes INTEGER
);

CREATE TABLE IF NOT EXISTS policy (
  k TEXT PRIMARY KEY,
  v TEXT NOT NULL,
  hlc INTEGER NOT NULL
);

-- Search & Semantic Index ---------------------------------------------------
CREATE VIRTUAL TABLE IF NOT EXISTS fts USING fts5(
  path, title, body, file_id UNINDEXED, version_id UNINDEXED, folder_id UNINDEXED,
  tokenize = 'porter unicode61'
);

CREATE TABLE IF NOT EXISTS passages (
  id INTEGER PRIMARY KEY,
  file_id TEXT NOT NULL,
  version_id TEXT NOT NULL,
  folder_id TEXT NOT NULL,
  ord INTEGER NOT NULL,
  heading TEXT,
  start_line INTEGER,
  end_line INTEGER,
  text TEXT NOT NULL,
  model TEXT,
  embedding BLOB
);

CREATE TABLE IF NOT EXISTS index_queue (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  file_id TEXT NOT NULL,
  version_id TEXT NOT NULL,
  folder_id TEXT NOT NULL,
  attempts INTEGER NOT NULL DEFAULT 0,
  next_retry_at INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  created_at INTEGER NOT NULL,
  UNIQUE (file_id, version_id)
);

CREATE INDEX IF NOT EXISTS idx_files_folder ON files(folder_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_versions_file ON versions(file_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ops_relay_seq ON ops(relay_seq);
CREATE INDEX IF NOT EXISTS idx_audit_at ON audit_log(at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_at ON activity(at DESC);

-- +goose Down
DROP TABLE IF EXISTS index_queue;
DROP TABLE IF EXISTS passages;
DROP TABLE IF EXISTS fts;
DROP TABLE IF EXISTS policy;
DROP TABLE IF EXISTS activity;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS transfers;
DROP TABLE IF EXISTS sync_state;
DROP TABLE IF EXISTS ops;
DROP TABLE IF EXISTS doc_snapshots;
DROP TABLE IF EXISTS doc_updates;
DROP TABLE IF EXISTS docs;
DROP TABLE IF EXISTS runs;
DROP TABLE IF EXISTS agent_tokens;
DROP TABLE IF EXISTS agents;
DROP TABLE IF EXISTS branch_entries;
DROP TABLE IF EXISTS branches;
DROP TABLE IF EXISTS assignments;
DROP TABLE IF EXISTS dependencies;
DROP TABLE IF EXISTS chunks;
DROP TABLE IF EXISTS version_chunks;
DROP TABLE IF EXISTS versions;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS keys;
DROP TABLE IF EXISTS folder_access;
DROP TABLE IF EXISTS folders;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS members;
