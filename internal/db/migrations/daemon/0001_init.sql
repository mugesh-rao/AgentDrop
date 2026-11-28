-- +goose Up
CREATE TABLE IF NOT EXISTS accounts (
  id TEXT PRIMARY KEY,
  relay_url TEXT NOT NULL,
  user_id TEXT NOT NULL,
  user_name TEXT NOT NULL,
  user_email TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS device (
  id TEXT PRIMARY KEY,
  account_id TEXT,
  name TEXT NOT NULL,
  platform TEXT NOT NULL,
  sign_pub BLOB NOT NULL,
  box_pub BLOB NOT NULL,
  keychain_ref TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS device_settings (
  k TEXT PRIMARY KEY,
  v TEXT NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS runners (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  command TEXT NOT NULL,
  args_json TEXT NOT NULL DEFAULT '[]',
  env_json TEXT NOT NULL DEFAULT '{}',
  is_custom INTEGER NOT NULL DEFAULT 0,
  available INTEGER NOT NULL DEFAULT 0,
  detected_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS workspaces (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  owner_id TEXT NOT NULL,
  db_path TEXT NOT NULL,
  plan TEXT NOT NULL DEFAULT 'free',
  is_active INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS runners;
DROP TABLE IF EXISTS device_settings;
DROP TABLE IF EXISTS device;
DROP TABLE IF EXISTS accounts;
