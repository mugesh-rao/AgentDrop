# AgentDrop: Full-Stack & Backend Implementation Plan

> **Status:** Planning (do not implement until approved).  
> **Scope:** Complete production wiring across **React + Vite (`apps/desktop/src`)** ↔ **Tauri v2 Rust Shell (`apps/desktop/src-tauri`)** ↔ **Go Sidecar Daemon (`cmd/agentdropd`)** ↔ **Hosted Multi-Tenant Relay (`cmd/agentdrop-relay`)**, backed by real SQLite/Postgres databases, Clerk authentication, unique collaboration keys, real-time WebSocket sync, and offline-first CRDT/chunk convergence.  
> **Related:** [Tech.md](Tech.md) · [Docs-Plan.md](Docs-Plan.md) · [Design.md](Design.md) · [PRD](../agent_drive_prd.md)

---

## 1. Current State & Target Architecture

### 1.1 What exists today
- **Frontend (`apps/desktop/src`)**: Complete UI built with React 19, TypeScript, Tailwind CSS v4, Zustand (`useWorkspaceStore`, `useDocsStore`), and Hugeicons. Currently backed by `data/mockData.ts` and `lib/docsSync.ts` (`localStorage` + `BroadcastChannel`).
- **Tauri v2 + Vite (`apps/desktop/src-tauri`)**: Rust crate (`agentdrop`), `tauri.conf.json` (1440×900, min 1200×760), system tray icon, `capabilities/default.json` (window dragging + core permissions), generated brand icons, and Vite 8 dev/build wiring (`vite.config.ts`).
- **Not yet built**: Go sidecar (`cmd/agentdropd`), `internal/*` packages, real SQLite/Postgres persistence, `src/services/` API/WebSocket layer, Clerk auth + unique collaboration keys, and hosted relay.

### 1.2 End-to-End Runtime Architecture

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│ Desktop App (Tauri v2)                                                      │
│                                                                             │
│  ┌──────────────────────────────┐      ┌─────────────────────────────────┐  │
│  │ React + Vite + TS            │ IPC  │ Rust Shell (src-tauri)          │  │
│  │ • pages/* & components/*     │◄────►│ • Spawns/monitors agentdropd    │  │
│  │ • stores (Zustand)           │      │ • Ephemeral port + auth secret  │  │
│  │ • src/services/* (HTTP + WS) │      │ • System tray + OS notifications│  │
│  └──────────────┬───────────────┘      └────────────────┬────────────────┘  │
│                 │ HTTP/JSON + WebSocket                 │ stdout/SIGTERM    │
│                 │ http://127.0.0.1:<port>               │                   │
│                 ▼                                       ▼                   │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │ Go Sidecar Daemon (`agentdropd --desktop`)                            │  │
│  │ • SQLite WAL (`~/.agentdrop/agentdrop.db`) — local-first truth        │  │
│  │ • FastCDC + BLAKE3 Chunk Store (`~/.agentdrop/chunks/`)               │  │
│  │ • Docs CRDT Engine (Yjs update log + `.md` projection)                │  │
│  │ • CoW Branching + Planfence Provenance + Secret/PII Scanner           │  │
│  │ • Embedded MCP Server (`127.0.0.1:3939/mcp` via `mcp-go`)             │  │
│  │ • Local Loopback NFSv3 Mount (`go-nfs` → `~/AgentDrop` / `Z:\`)       │  │
│  │ • QUIC P2P Swarm (`quic-go`) + S3/R2 Hybrid Adapter                   │  │
│  └──────────────────────────┬──────────────────────────┬─────────────────┘  │
└─────────────────────────────┼──────────────────────────┼────────────────────┘
                              │ QUIC (Direct P2P)        │ HTTPS + WSS
                              ▼                          ▼
                 ┌────────────────────────┐ ┌─────────────────────────────────┐
                 │ Teammate `agentdropd`  │ │ Hosted Relay (`agentdrop-relay`)│
                 │ (LAN / WAN peer)       │ │ • Clerk JWT verification (JWKS) │
                 └────────────────────────┘ │ • Multi-tenant workspace ACLs   │
                                            │ • Unique user/invite keys       │
                                            │ • Encrypted delta & chunk relay │
                                            │ • Postgres (metadata & seq log) │
                                            └─────────────────────────────────┘
```

**Design invariant:** The React webview **only** talks to `agentdropd` on `127.0.0.1:<ephemeral_port>` (with a per-session bearer token) and to Tauri IPC. All internet traffic (Clerk token exchange, relay WebSocket, QUIC P2P, S3/R2) is handled by `agentdropd` so offline mode works identically whether disconnected or online.

---

## 2. Authentication, Multi-Tenancy & Unique Collaboration Keys

### 2.1 Clerk Identity + Local Session
- **Auth provider:** Clerk (`@clerk/clerk-react` in webview or OAuth PKCE loopback flow via Tauri + Clerk JWKS verification in Go).
  - Desktop sign-in opens Clerk's hosted sign-in in the system browser / webview and returns a short-lived Clerk JWT + refresh token stored in the OS keychain (via Tauri / Go keyring) so the app stays signed in across restarts.
  - **Offline grace:** Once signed in, `agentdropd` caches the verified user profile and workspace memberships locally in SQLite so the user can open workspaces, edit Docs, and drop files offline.

### 2.2 Multi-Tenant Workspaces
- Every workspace (`tenant_id`) is an isolated boundary with its own encryption key ring, folders, files, docs, branches, agents, and audit log.
- Switching workspaces in `Sidebar.tsx` switches the active `workspace_id` context across all `src/services/*` calls and WebSocket subscriptions.
- **Roles:** `Owner`, `Can edit`, `Scoped access`, `Read only` (matching `FolderRole` in `types/workspace.ts`), enforced server-side on `agentdrop-relay` and peer-side in `agentdropd`.

### 2.3 Unique User & Workspace Collaboration Keys
To let remote teammates collaborate immediately (even before full org provisioning):
- **User Collaboration Key (`adk_usr_<base58>`):** Generated on first sign-in from an Ed25519 public identity key + short checksum. Users can copy/share their unique key from the account/invite UI.
- **Workspace Invite Key (`adk_inv_<token>`):** Created by `InviteTeamModal` with a target role (`Can edit`, `Scoped access`, `Read only`) and optional expiry/uses.
  - Teammate pastes the invite key (or clicks an `agentdrop://join/<token>` deep link) → `agentdrop-relay` validates the key, binds their Clerk `user_id` + `adk_usr_*` public key to the workspace, and wraps the workspace/folder symmetric key for their public key.
- **Agent Scoped Tokens (`adk_agt_<token>`):** Generated by `ConnectAgentModal` (`Local` or `Cloud` sandbox). Scoped to specific folder paths and permissions (`Read`, `Append`, `Write`, `Branch only`) with configurable TTL (`5m`, `1h`, `8h`, `24h` from `AppSettings.tokenTtl`).

---

## 3. Real Database Schema

### 3.1 Local Sidecar DB (`SQLite` via `modernc.org/sqlite`, WAL mode)
Location: `~/.agentdrop/agentdrop.db`

| Table | Key Columns | Purpose |
| :--- | :--- | :--- |
| `workspaces` | `id`, `name`, `plan`, `owner_id`, `encrypted_master_key`, `created_at` | Multi-tenant workspace registry |
| `users` | `id` (Clerk ID), `collab_key`, `name`, `email`, `initials`, `role`, `public_key` | Local user & teammate directory |
| `folders` | `id`, `workspace_id`, `name`, `owner_id`, `storage_mode`, `encrypted`, `description` | Shared folders (`FilesPage`) |
| `folder_access` | `folder_id`, `actor_id`, `actor_type` (`human`\|`agent`), `role` | Folder-level RBAC |
| `files` | `id`, `workspace_id`, `folder_id`, `name`, `kind`, `owner_id`, `status`, `size_bytes`, `current_version_hash`, `assigned_to_id`, `updated_at` | Drive files & metadata |
| `file_chunks` | `version_hash`, `seq`, `chunk_hash` (BLAKE3), `offset`, `length` | FastCDC chunk manifest |
| `file_dependencies` | `file_id`, `source_file_id`, `source_version_hash`, `status` | Planfence stale-source detection |
| `transfers` | `id`, `workspace_id`, `file_id`, `direction`, `connection`, `progress`, `bytes_done`, `bytes_total`, `paused`, `created_at` | Active & completed P2P/cloud transfers |
| `assignments` | `id`, `workspace_id`, `file_id`, `folder_id`, `assigned_by`, `assigned_to_id`, `status`, `instructions`, `due`, `updated_at` | Human & agent task inbox |
| `branches` | `id`, `workspace_id`, `name`, `agent_id`, `task`, `status`, `base_folder_id`, `base_snapshot_hash`, `conflict_with`, `created_at` | Copy-on-Write agent branches |
| `branch_changes` | `branch_id`, `path`, `change_type`, `additions`, `deletions`, `new_version_hash` | Per-file branch diff entries |
| `agents` | `id`, `workspace_id`, `name`, `handle`, `tool`, `connection`, `status`, `token_hash`, `token_expires_at`, `last_seen` | Connected MCP / sandbox agents |
| `docs` | `id`, `workspace_id`, `folder_id`, `title`, `md_path`, `md_hash`, `status`, `created_by`, `updated_at` | Notion-style collaborative pages |
| `doc_updates` | `doc_id`, `seq`, `actor_id`, `update_enc` (BLOB), `synced` (0\|1), `created_at` | Offline-first CRDT update log |
| `doc_snapshots` | `doc_id`, `version`, `state_enc` (BLOB), `upto_seq`, `label`, `created_at` | Compaction & version history |
| `doc_attachments` | `doc_id`, `file_id`, `created_at` | Files uploaded/dropped inside a Doc page |
| `audit_log` | `id`, `workspace_id`, `timestamp`, `actor_id`, `actor_type`, `action`, `path`, `version_hash`, `detail` | Immutable security & activity log |
| `outbox_events` | `id`, `workspace_id`, `event_type`, `payload_json`, `synced`, `created_at` | Offline mutation queue synced on reconnect |

### 3.2 Hosted Relay DB (`PostgreSQL`)
Stores encrypted workspace envelopes, `workspace_invites`, `users` (Clerk ID + `collab_key` + public key), `sync_cursors`, and opaque encrypted `doc_updates` / `chunk_refs` (zero plaintext stored on relay).

---

## 4. Docs, Markdown Paste, Page File Uploads & Real-Time Sync

1. **Rich Notion-style Editor (`DocsPage` + `Tiptap 3` + `Yjs`):**
   - Replace `BlockEditor.tsx` & `lib/docsSync.ts` with Tiptap 3 (`@tiptap/react`, `@tiptap/starter-kit`, `@tiptap/markdown`, `@tiptap/extension-collaboration`, `@tiptap/extension-collaboration-caret`).
   - Pasting Markdown parses directly into Tiptap blocks with zero UI freeze (targets in [Docs-Plan.md §9](Docs-Plan.md#9-performance-targets)).
2. **Files inside Docs Pages:**
   - Dropping or uploading a file inside a Doc page calls `filesService.uploadFile(folderId, file)` → chunks via FastCDC+BLAKE3 in `agentdropd`, creates a `DriveItem` + `doc_attachments` link, and inserts a relative Markdown/card reference (`![name](./assets/name)` or `[file: name]`) that syncs to all workspace members.
3. **Offline → Online Convergence:**
   - Offline edits persist immediately to `y-indexeddb` in the webview and `doc_updates (synced = 0)` + `outbox_events` in `agentdropd` SQLite.
   - On reconnect, `agentdropd` exchanges state vectors / sequence numbers over WebSocket with `agentdrop-relay` (and QUIC with LAN peers), merges CRDT updates, updates `synced = 1`, and pushes live deltas to the webview.

---

## 5. Frontend `src/services/` Layer & Store Wiring

Create `apps/desktop/src/services/` so components and Zustand stores never call `fetch` or `invoke` directly:

| Service File | Responsibility |
| :--- | :--- |
| `src/services/tauri.ts` | Tauri IPC wrapper (`get_runtime_info`, `get_daemon_connection`, `pick_files`, `open_mount_path`) with browser fallback |
| `src/services/api.ts` | Base HTTP/JSON client (`127.0.0.1:<port>`) injecting `X-AgentDrop-Token` & `X-Workspace-Id` |
| `src/services/ws.ts` | Reconnecting WebSocket client (`/ws`) multiplexing `transfer.progress`, `doc.update`, `doc.presence`, `branch.event`, `agent.status`, `assignment.event`, `sync.status` |
| `src/services/authService.ts` | Clerk session lifecycle, current user profile, unique `collabKey` retrieval, invite key creation/redemption |
| `src/services/workspaceService.ts` | Workspace CRUD, switching, teammates, folder creation, folder access roles, settings sync |
| `src/services/filesService.ts` | File upload (multipart/stream to `agentdropd`), download/open, versions, Planfence `markCurrent`, search |
| `src/services/docsService.ts` | Doc CRUD, Yjs `DocProvider` over `ws.ts`, markdown import/export, file attachment inside pages |
| `src/services/assignmentsService.ts` | Create/update/request-redo assignments |
| `src/services/branchesService.ts` | List diffs, merge, discard, rebase CoW branches |
| `src/services/agentsService.ts` | Connect/disconnect MCP & sandbox agents, issue/revoke scoped tokens |

**Store refactoring:**
- `useWorkspaceStore.ts` and `useDocsStore.ts` hydrate from `agentdropd` on startup (`hydrateWorkspace(workspaceId)`), perform optimistic UI updates backed by `services/*` calls, and apply incoming WebSocket events in real time.
- Remove `data/mockData.ts` from production paths (keep only behind an optional `VITE_DEMO_MODE=true` flag for UI-only previews).

---

## 6. Tauri v2 ↔ Go Sidecar (`agentdropd`) Wiring

1. **Binary bundling (`tauri.conf.json`):**
   - Configure `"externalBin": ["binaries/agentdropd"]` once `cmd/agentdropd` builds.
   - Add a root build script (`scripts/build-sidecar.ps1` and `Makefile`) that compiles `cmd/agentdropd` for the exact Rust target triple (e.g. `agentdropd-x86_64-pc-windows-msvc.exe` on Windows, `aarch64-apple-darwin` on Apple Silicon, `x86_64-unknown-linux-gnu` on Linux).
2. **Rust lifecycle (`apps/desktop/src-tauri/src/lib.rs`):**
   - On `setup`, generate a cryptographically random 32-byte session secret and find an available `127.0.0.1:<port>`.
   - Spawn `agentdropd --desktop --port <port> --token <secret> --data-dir <app_data_dir>` using `tauri-plugin-shell` sidecar API.
   - Expose `#[tauri::command] fn get_daemon_connection() -> DaemonConnection { url, ws_url, token }` to `src/services/tauri.ts`.
   - On app exit (`RunEvent::Exit`), send graceful shutdown (`POST /internal/shutdown` or `SIGTERM`) so SQLite WAL flushes and `go-nfs` unmounts cleanly.

---

## 7. Go Workspace Structure (`cmd/` & `internal/`)

```text
AgentDrop/
├── go.mod / go.sum
├── cmd/
│   ├── agentdropd/main.go          # Desktop sidecar (`--desktop`) & sandbox (`--headless`)
│   └── agentdrop-relay/main.go     # Multi-tenant relay & Clerk-authenticated coordinator
├── internal/
│   ├── api/                        # Local HTTP + WebSocket server for React UI
│   ├── auth/                       # Clerk JWKS verifier, Ed25519 user keys, invite & agent tokens
│   ├── store/                      # SQLite (sidecar) & Postgres (relay) repositories + migrations
│   ├── chunker/                    # FastCDC + BLAKE3 chunking & verification
│   ├── sync/                       # QUIC P2P swarm + S3/R2 adapter + relay delta sync
│   ├── docs/                       # Yjs update log, snapshots, `.md` projection, attachments
│   ├── branch/                     # Copy-on-Write branches, 3-way/CSV merge, Planfence checks
│   ├── guardrail/                  # Pre-sync secret/PII scanner & bloat blocker
│   ├── mcp/                        # `mcp-go` server (`drive_search`, `drive_read_slice`, `drive_write`, `drive_patch`, `drive_branch`, `drive_status`)
│   └── vfs/                        # `go-nfs` loopback mount
```

---

## 8. Recommended Skills & Tooling Setup

Before starting Phase 1 implementation, the environment already has `go1.23.6`, `rustc 1.97.1`, `cargo 1.97.1`, `pnpm 11.1.2`, and `node v22.19.0`. You can optionally install specialized skills from `skills.sh` (e.g., Go, Rust/Tauri, Clerk) using `npx skills add <repo>` to standardize code generation and review.

---

## 9. Phased Implementation Roadmap

### Phase 1: Go Module, SQLite Database & Local API (`agentdropd` Core)
- Initialize `go.mod`, `cmd/agentdropd`, `internal/store` (SQLite schema + migrations), and `internal/api` (HTTP + WebSocket server with session token middleware).
- Implement `internal/chunker` (`fastcdc-go` + `blake3`) and file upload/download endpoints.
- **Accept:** `go test ./...` passes; `agentdropd` starts, migrates SQLite, chunks an uploaded file, and serves workspace/folder/file endpoints.

### Phase 2: Tauri v2 Sidecar Wiring & Frontend `src/services/`
- Wire `tauri-plugin-shell` in `apps/desktop/src-tauri` to spawn/monitor/stop `agentdropd` and expose `get_daemon_connection`.
- Build `apps/desktop/src/services/*` (`api.ts`, `ws.ts`, `tauri.ts`, and domain services) and connect `useWorkspaceStore` to real SQLite-backed endpoints.
- **Accept:** Launching `pnpm --dir apps/desktop tauri dev` starts `agentdropd` automatically; creating folders, dropping/uploading files, and assigning tasks persist across app restarts.

### Phase 3: Clerk Auth, Multi-Tenancy & Unique Collaboration Keys
- Integrate Clerk auth flow + `internal/auth` (Ed25519 user collaboration keys `adk_usr_*`, workspace invite keys `adk_inv_*`, and scoped agent tokens `adk_agt_*`).
- Wire `InviteTeamModal`, workspace switcher, and folder RBAC enforcement.
- **Accept:** Two users sign in with Clerk, one creates a workspace and shares an invite key, the second joins and sees only permitted folders.

### Phase 4: Docs (Tiptap 3 + Yjs), Page File Uploads & Offline-First Sync
- Install Tiptap 3 + Yjs + `y-indexeddb` in `apps/desktop`; replace `BlockEditor.tsx` and `lib/docsSync.ts` with `services/docsService.ts` + `internal/docs`.
- Support pasting Markdown, dropping/uploading files inside a Doc page, and offline queuing (`synced = 0` → `synced = 1`).
- **Accept:** Edits and page attachments survive offline restarts; two clients converge in < 300 ms on reconnect without lost text.

### Phase 5: Hosted Relay (`agentdrop-relay`), QUIC P2P & S3/R2 Hybrid Sync
- Build `cmd/agentdrop-relay` (Clerk JWT verification, encrypted WebSocket delta relay, Postgres metadata).
- Wire `internal/sync` (`quic-go` LAN/WAN P2P + S3/R2 fallback + relay catch-up).
- **Accept:** Two remote devices sync files and Docs live over P2P or relay; relay database holds zero plaintext.

### Phase 6: CoW Branches, Planfence, Embedded MCP & `go-nfs` Mount
- Implement `internal/branch`, `internal/guardrail` (secret scanner), `internal/mcp` (`mcp-go`), and `internal/vfs` (`go-nfs`).
- Wire `BranchesPage`, `AgentsPage`, `AuditLogPage`, and `TopBar` drive mount toggle to live daemon state.
- **Accept:** Claude Code / Cursor / Codex connects via MCP, edits on a CoW branch, triggers Planfence if upstream changes, and user merges or discards in the UI.

---

## 10. Verification Checklist (Per Phase)

| Layer | Command |
| :--- | :--- |
| **Go** | `go test ./...` and `go vet ./...` |
| **Rust / Tauri** | `cargo check --manifest-path apps/desktop/src-tauri/Cargo.toml` |
| **Frontend** | `pnpm --dir apps/desktop build` (`tsc -b && vite build`) and `pnpm --dir apps/desktop lint` (`oxlint`) |
| **Desktop E2E** | `pnpm --dir apps/desktop tauri dev` |
