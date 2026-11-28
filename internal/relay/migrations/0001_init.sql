-- +goose Up
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  auth_subject TEXT NOT NULL UNIQUE,
  email TEXT NOT NULL,
  name TEXT NOT NULL,
  created_at BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
  id TEXT PRIMARY KEY,
  user_id TEXT,
  agent_id TEXT,
  workspace_id TEXT,
  sign_pub BYTEA NOT NULL,
  box_pub BYTEA NOT NULL,
  name TEXT NOT NULL,
  platform TEXT NOT NULL,
  created_at BIGINT NOT NULL,
  revoked_at BIGINT,
  last_seen BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
  hash BYTEA PRIMARY KEY,
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  expires_at BIGINT NOT NULL,
  rotated_from BYTEA
);

CREATE TABLE IF NOT EXISTS workspaces (
  id TEXT PRIMARY KEY,
  name_enc BYTEA NOT NULL,
  owner_id TEXT NOT NULL REFERENCES users(id),
  created_at BIGINT NOT NULL,
  plan TEXT NOT NULL DEFAULT 'free'
);

CREATE TABLE IF NOT EXISTS roster (
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  workspace_role TEXT NOT NULL,
  status TEXT NOT NULL,
  PRIMARY KEY (workspace_id, user_id)
);

CREATE TABLE IF NOT EXISTS folder_roles (
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  folder_id TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  role TEXT NOT NULL,
  path_prefix_enc BYTEA NOT NULL DEFAULT '\x',
  hlc BIGINT NOT NULL,
  PRIMARY KEY (workspace_id, folder_id, actor_id, path_prefix_enc)
);

CREATE TABLE IF NOT EXISTS wrapped_keys (
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  scope TEXT NOT NULL,
  epoch INT NOT NULL,
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  wrapped BYTEA NOT NULL,
  created_by TEXT NOT NULL,
  PRIMARY KEY (workspace_id, scope, epoch, device_id)
);

CREATE TABLE IF NOT EXISTS invites (
  id TEXT PRIMARY KEY,
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  email_hash BYTEA,
  code_hash BYTEA NOT NULL UNIQUE,
  role TEXT NOT NULL,
  folders_json TEXT NOT NULL,
  uses_left INT NOT NULL,
  expires_at BIGINT NOT NULL,
  created_by TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ops (
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  relay_seq BIGSERIAL,
  origin_device TEXT NOT NULL,
  origin_seq BIGINT NOT NULL,
  scope TEXT NOT NULL,
  entity_kind TEXT NOT NULL,
  size INT NOT NULL,
  envelope BYTEA NOT NULL,
  received_at BIGINT NOT NULL,
  PRIMARY KEY (workspace_id, relay_seq),
  UNIQUE (origin_device, origin_seq)
);

CREATE TABLE IF NOT EXISTS cursors (
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  acked_seq BIGINT NOT NULL,
  PRIMARY KEY (device_id, workspace_id)
);

CREATE TABLE IF NOT EXISTS blobs (
  workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  object_key TEXT NOT NULL,
  size BIGINT NOT NULL,
  created_at BIGINT NOT NULL,
  PRIMARY KEY (workspace_id, object_key)
);

CREATE TABLE IF NOT EXISTS device_codes (
  device_code TEXT PRIMARY KEY,
  user_code TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL,
  user_id TEXT,
  expires_at BIGINT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS device_codes;
DROP TABLE IF EXISTS blobs;
DROP TABLE IF EXISTS cursors;
DROP TABLE IF EXISTS ops;
DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS wrapped_keys;
DROP TABLE IF EXISTS folder_roles;
DROP TABLE IF EXISTS roster;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS users;
