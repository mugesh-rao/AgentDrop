# AgentDrop Backend: Full Implementation Plan

> **Status:** Plan, ready to implement phase by phase (section 24).
> **Replaces:** the earlier draft of this file. Where it differs from [Tech.md](Tech.md) or [Docs-Plan.md](Docs-Plan.md), this file wins (see section 1.2).
> **Related:** [Tech.md](Tech.md) · [Docs-Plan.md](Docs-Plan.md) · [Design.md](../brand/Design.md) · [PRD](../agent_drive_prd.md)

**In scope:** files and drops, storage and sync (local, P2P, relay, S3/R2), real-time updates, assignments, team invites and roles, settings, docs, branches, Planfence, guardrails, audit, MCP server, ACP agent runner, and the semantic index (vector DB) that MCP agents query.
**Out of scope:** pricing, plans, billing and payments. The code leaves room for them (a `plan` column, feature flags) and nothing else.

---

## Contents

1. [Decisions at a glance](#1-decisions-at-a-glance)
2. [System architecture](#2-system-architecture)
3. [Repository layout](#3-repository-layout)
4. [Desktop process model (Tauri ⇄ daemon)](#4-desktop-process-model-tauri--daemon)
5. [Frontend ⇄ daemon API](#5-frontend--daemon-api)
6. [Identity, workspaces, invites and roles](#6-identity-workspaces-invites-and-roles)
7. [Data model](#7-data-model)
8. [Sync engine](#8-sync-engine)
9. [Storage and transfers](#9-storage-and-transfers)
10. [The drive on disk](#10-the-drive-on-disk)
11. [Files, drops, versions and search](#11-files-drops-versions-and-search)
12. [Docs](#12-docs)
13. [Assignments and Planfence](#13-assignments-and-planfence)
14. [Branches and merging](#14-branches-and-merging)
15. [Guardrails and audit log](#15-guardrails-and-audit-log)
16. [MCP server](#16-mcp-server)
17. [ACP agent runner](#17-acp-agent-runner)
18. [Semantic index (vector DB)](#18-semantic-index-vector-db)
19. [Settings and notifications](#19-settings-and-notifications)
20. [Security model](#20-security-model)
21. [Reliability, performance and observability](#21-reliability-performance-and-observability)
22. [Build, packaging and deployment](#22-build-packaging-and-deployment)
23. [Testing](#23-testing)
24. [Phases](#24-phases)
25. [Risks and open questions](#25-risks-and-open-questions)
26. [Sources](#26-sources)

---

## 1. Decisions at a glance

### 1.1 The stack

| Area | Choice | Why |
| :--- | :--- | :--- |
| Desktop shell | Tauri v2 (exists in `apps/desktop/src-tauri`) | Small, native tray, sidecar support |
| UI | React 19 + Zustand (exists) | Already built; only the data source changes |
| Core | One Go binary, `agentdropd` | The same binary runs on desktops and in headless cloud sandboxes |
| Server | One Go binary, `agentdrop-relay`, plus Postgres | Coordinates, relays, stores encrypted data. Teams can self-host it |
| UI ⇄ daemon API | **Connect-RPC (protobuf)** over `127.0.0.1` for requests and the event stream, plus **one WebSocket** for live doc editing | Typed code generated for Go and TS. Docs use the standard Yjs sync protocol |
| Daemon ⇄ relay | Connect-RPC over HTTPS, plus a WebSocket push channel | Works through firewalls and proxies |
| Daemon ⇄ daemon | QUIC (`quic-go`), using the same protobuf frames | Fast LAN/WAN transfers, many streams per connection |
| Local DB | SQLite via `ncruces/go-sqlite3` (pure Go, no CGo), WAL mode, with FTS5 and `sqlite-vec` | One file holds metadata, full-text search and vectors. Cross-compiles easily |
| Queries and migrations | `sqlc` + `goose` (SQL files embedded in the binary) | Typed queries, versioned schema |
| Server DB | Postgres 16 + `pgx` + `sqlc` + `goose` | |
| Chunking and hashing | FastCDC (`jotfs/fastcdc-go`) + BLAKE3 (`zeebo/blake3`) | Dedup and delta sync |
| Encryption | X25519 + XChaCha20-Poly1305 (`golang.org/x/crypto`), Ed25519 signatures | End to end: the relay and buckets never see content or file names |
| Docs CRDT | Yjs in the UI (Tiptap 3), **`reearth/ygo`** in Go (fallback `Deln0r/ygo`) | Go must read docs for the `.md` file copy, MCP and search |
| MCP | Official `modelcontextprotocol/go-sdk` (v1.x), Streamable HTTP plus stdio | Official, maintained, follows the latest spec |
| ACP | `coder/acp-go-sdk`, with AgentDrop as the **client** | AgentDrop can launch Claude Code, Codex or Gemini on an assignment |
| Vector search | `sqlite-vec` in the same SQLite file, plus FTS5 BM25, combined with reciprocal rank fusion | No extra server. Respects folder permissions |
| Embeddings | Pluggable: local Ollama (default), or an API key the workspace opts into | Content stays local unless the team chooses otherwise |
| Secrets on device | OS keychain via `zalando/go-keyring` | Device keys and refresh tokens never touch plain files |
| Sign-in | The relay handles sign-in (Clerk when hosted, any OIDC provider when self-hosted). The desktop uses a device-code flow in the system browser | Google and Microsoft block OAuth inside webviews. The same flow works in headless sandboxes |

### 1.2 Changes from the earlier drafts

| Earlier plan | Now | Reason |
| :--- | :--- | :--- |
| `go-nfs` loopback mount as the drive | **v1: a real synced folder** (`~/AgentDrop`) with a file watcher. **v2: native placeholders** (Windows Cloud Files API, macOS File Provider, Linux FUSE) | Windows 11 Home has no NFS client, and NFS mounts are fragile on laptops that sleep. NFS stays an optional Linux/macOS mode |
| `y-indexeddb` in the webview for offline docs | **Removed.** The daemon on the same machine stores everything | The webview never loses the daemon when the internet drops, so one store is enough. The browser demo keeps the localStorage sync |
| `mark3labs/mcp-go` | `modelcontextprotocol/go-sdk` | It is the official SDK and supports the newest protocol version |
| `modernc.org/sqlite` | `ncruces/go-sqlite3` | `sqlite-vec` has a ready build for it, and it is still CGo-free |
| Rust picks the port and passes the token in argv | The daemon binds port 0 and reports the port. The token goes through stdin | Avoids port races. Tokens in argv are visible to other processes |
| Relay orders everything | Each device's changes are numbered, and merges use hybrid logical clocks (HLC) | LAN peers must sync while the relay is unreachable |

---

## 2. System architecture

```text
┌──────────────────────────── Desktop (Windows / macOS / Linux) ──────────────────────────────┐
│                                                                                             │
│  React UI (webview)                 Tauri shell (Rust)                                      │
│  pages → stores → services/ ──IPC──► spawn + watch daemon, tray, OS notifications,          │
│        │                             deep links (agentdrop://), native file paths, updater  │
│        │ Connect-RPC + WS (127.0.0.1, session token)                                        │
│        ▼                                                                                    │
│  ┌───────────────────────────────── agentdropd ───────────────────────────────────────────┐ │
│  │ api      Connect handlers, event stream, docs WebSocket                                │ │
│  │ core     workspaces, files, docs, assignments, branches, agents, settings, audit       │ │
│  │ sync     op log, HLC, version vectors, relay client, peer gossip                       │ │
│  │ storage  FastCDC + BLAKE3 chunk store, encryption, S3/R2 adapter, transfer scheduler   │ │
│  │ fsync    ~/AgentDrop watcher and writer                                                │ │
│  │ index    text extraction, FTS5, embeddings, sqlite-vec                                 │ │
│  │ mcp      MCP server (127.0.0.1:3939/mcp + stdio)       acp   agent runner (stdio)      │ │
│  │ guard    secret scanner, bloat blocker, circuit breaker                                │ │
│  │ SQLite: ~/.agentdrop/daemon.db + workspaces/<id>/meta.db       chunks: workspaces/<id>/ │ │
│  └───────────────┬──────────────────────────────┬──────────────────────────────┬──────────┘ │
│                  │ MCP / ACP                    │                              │            │
│       Claude Code, Cursor, Codex, Gemini        │                              │            │
└─────────────────────────────────────────────────┼──────────────────────────────┼────────────┘
                                   QUIC (direct)  │                              │ HTTPS + WSS
                            ┌─────────────────────▼─────┐        ┌───────────────▼───────────────────┐
                            │ Teammate's agentdropd     │        │ agentdrop-relay (hosted or self)  │
                            │ (LAN: mDNS, WAN: punched) │◄──────►│ sign-in, devices, roster, invites │
                            └───────────────────────────┘ QUIC   │ encrypted op log, peer rendezvous │
                                                       fallback  │ relayed QUIC, presigned R2 URLs,  │
                            ┌───────────────────────────┐        │ invite email                      │
                            │ Cloud sandbox             │◄──────►│ Postgres                          │
                            │ agentdropd --headless     │        └───────────────┬───────────────────┘
                            └───────────────────────────┘                        │
                                                                    S3 / R2 (BYO or managed), encrypted chunks
```

### 2.1 What each part owns

| Part | Owns | Never does |
| :--- | :--- | :--- |
| React UI | Screens, optimistic UI, local view state | Talks to the internet; holds keys; reads files directly |
| Tauri shell | Daemon lifecycle, tray, notifications, deep links, file pickers, auto-update | Business logic |
| `agentdropd` | All data, sync, crypto, MCP, ACP, index. The **source of truth on each device** | Trusts the relay with plaintext |
| `agentdrop-relay` | Accounts, device registry, membership roster, invites, encrypted op storage, rendezvous, relayed traffic, presigned URLs | Reads content, file names or doc text |
| S3 / R2 | Encrypted chunks | Anything else |

### 2.2 Rules that hold everywhere

1. **Local first.** Every user action commits to local SQLite first and appears in the UI at once. Sync happens afterwards.
2. **The UI talks only to its own daemon.** All network traffic goes through the daemon, so the app behaves the same online and offline.
3. **End-to-end encryption.** Content, names, doc text and assignment notes leave a device only encrypted with a folder key or the workspace key.
4. **One write path.** The UI, the synced folder, MCP agents and ACP agents all go through the same `core` services, so guardrails, audit and Planfence apply to every one of them.
5. **Agents are actors.** An agent has an id, a scoped token and audit entries, exactly like a person.

---

## 3. Repository layout

One Go module at the repo root. The desktop app stays where it is.

```text
AgentDrop/
├── go.mod                              module github.com/agentdrop/agentdrop
├── buf.yaml, buf.gen.yaml              protobuf lint + codegen (Go + TS)
├── proto/agentdrop/v1/                 *.proto (section 5.2)
├── cmd/
│   ├── agentdropd/main.go              daemon: --desktop | --headless | mcp-stdio | doctor
│   └── agentdrop-relay/main.go         server
├── internal/
│   ├── api/                            Connect handlers, auth middleware, event stream, docs WS
│   ├── app/                            wiring: builds every service, starts and stops in order
│   ├── core/
│   │   ├── workspace/  files/  docs/  assign/  branch/  agents/  settings/  audit/  notify/
│   ├── sync/
│   │   ├── oplog/                      op envelope, HLC, version vectors, apply rules
│   │   ├── relayclient/                push/pull, WebSocket push channel, reconnect
│   │   ├── peer/                       QUIC transport, mDNS, hole punching, gossip
│   ├── storage/
│   │   ├── chunk/                      FastCDC + BLAKE3, content-addressed store, GC
│   │   ├── crypt/                      key ring, wrap/unwrap, chunk and op encryption
│   │   ├── remote/                     S3/R2 adapter, managed (presigned) adapter
│   │   └── transfer/                   scheduler, sources, resume bitmaps, throttling
│   ├── fsync/                          watcher, writer, ignore rules, placeholders (v2)
│   ├── index/                          extractors, chunker, FTS5, embedder, sqlite-vec, hybrid search
│   ├── mcp/                            tools, resources, token auth, budgets
│   ├── acp/                            agent registry, process supervisor, ACP client handlers
│   ├── guard/                          secret scanner, bloat rules, circuit breaker
│   ├── merge/                          diff3 text, CSV/JSONL row merge, markdown block merge
│   ├── ydoc/                           ygo wrapper, ProseMirror XML ⇄ markdown
│   ├── db/                             SQLite open, migrations, sqlc output
│   └── relay/                          server only: auth, roster, oplog store, rendezvous, relay QUIC, email
├── pkg/protocol/                       wire constants shared by daemon and relay
├── deploy/relay/                       Dockerfile, docker-compose.yml (relay + Postgres), fly.toml
├── scripts/                            build-sidecar.ps1, build-sidecar.sh, gen.sh
└── apps/desktop/
    ├── src/services/                   NEW: client layer (section 5.4)
    ├── src/gen/                        NEW: generated TS from proto (do not edit)
    └── src-tauri/binaries/             agentdropd-<target-triple>[.exe]
```

---

## 4. Desktop process model (Tauri ⇄ daemon)

### 4.1 Start-up handshake
1. Tauri `setup` creates a random 32-byte session token.
2. It spawns the sidecar with `tauri-plugin-shell`: `agentdropd --desktop --data-dir <app_data_dir> --listen 127.0.0.1:0`, and writes the token to its **stdin** as one line.
3. The daemon opens the DB, runs migrations, binds port 0 for the API and `127.0.0.1:3939` for MCP (falling back to a free port, saved in settings), then prints one JSON line on stdout:
   `{"event":"ready","api":"http://127.0.0.1:52144","mcp":"http://127.0.0.1:3939/mcp","version":"0.3.0","protocol":3}`
4. Rust stores this and exposes `get_daemon_connection() -> { apiUrl, wsUrl, token, version }`.
5. The UI calls it once, then talks to the daemon directly.

If the daemon is not ready within 10 s, or exits, the UI shows a full-screen "Starting AgentDrop…" or "AgentDrop stopped. Restart" state. Rust restarts the daemon with backoff (1 s, 2 s, 5 s, then stop and show **Send report**).

### 4.2 Lifecycle
| Event | Action |
| :--- | :--- |
| Window closed | Hide to tray. The daemon keeps syncing |
| Quit from tray | `Shutdown` RPC, wait up to 5 s (flush WAL, stop watchers, close QUIC), then kill |
| Second app launch | `tauri-plugin-single-instance` focuses the existing window |
| Sleep / wake | The daemon gets the OS power event through Rust (`PowerEvent` RPC), drops stale QUIC paths and reconnects at once |
| Update | `tauri-plugin-updater` downloads; on restart the new daemon migrates the DB. Downgrades are refused if the schema is newer |

### 4.3 Tauri plugins and commands
- Plugins: `shell` (sidecar), `notification`, `deep-link` (`agentdrop://join/<code>`, `agentdrop://open/<path>`), `single-instance`, `autostart` (Launch at login), `updater`, `dialog` (pick files/folders), `opener` (reveal in Explorer/Finder), `window-state`.
- Commands: `get_daemon_connection`, `get_runtime_info` (exists), `restart_daemon`, `reveal_path(path)`.
- Drag and drop: Tauri's `onDragDropEvent` gives native paths. The UI sends **paths** to the daemon (`ImportPaths`), so file bytes never pass through the webview.
- CSP in `tauri.conf.json` (today `null`): `default-src 'self'; connect-src 'self' http://127.0.0.1:* ws://127.0.0.1:* ipc: http://ipc.localhost; img-src 'self' data: blob: http://127.0.0.1:*; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com`.

### 4.4 Local API security
- Every request needs `Authorization: Bearer <session token>`. Compared in constant time.
- The `Origin` header must be one of `tauri://localhost`, `http://tauri.localhost`, `https://tauri.localhost` or, in dev only, `http://localhost:5173` and `http://localhost:3030`. This blocks web pages from calling the daemon (DNS-rebinding defence also checks `Host`).
- MCP on 3939 uses **agent tokens**, never the session token (section 16).
- Headless mode has no UI API unless `--api` is passed.

---

## 5. Frontend ⇄ daemon API

### 5.1 Three channels
| Channel | Transport | Used for |
| :--- | :--- | :--- |
| **RPC** | Connect protocol over HTTP/1.1 (`@connectrpc/connect-web`), JSON in dev and binary in production | Every read and write |
| **Event stream** | Connect server-streaming `EventService.Subscribe` | Real-time updates for every screen |
| **Docs socket** | `ws://127.0.0.1:<port>/docs/<docId>?token=…` speaking the **y-protocols** sync + awareness messages | Live editing, cursors (standard `y-websocket` provider in the UI) |

### 5.2 Services (`proto/agentdrop/v1`)

| Service | RPCs |
| :--- | :--- |
| `SessionService` | `GetStatus` (signed in, device, daemon version, relay online), `StartSignIn` → device code + URL, `PollSignIn`, `SignOut`, `Shutdown`, `PowerEvent` |
| `WorkspaceService` | `ListWorkspaces`, `CreateWorkspace`, `SwitchWorkspace`, `GetSnapshot` (everything a screen needs plus a cursor), `GetStats` (chart, heatmap, storage) |
| `MemberService` | `ListMembers`, `Invite(emails, role, folders)`, `CreateInviteLink`, `RevokeInvite`, `AcceptInvite(code)`, `SetMemberRole`, `RemoveMember`, `ListDevices`, `RevokeDevice` |
| `FolderService` | `CreateFolder`, `RenameFolder`, `SetFolderRole(folder, actor, role)`, `SetFolderStorage(on demand / offline)`, `DeleteFolder` |
| `FileService` | `ListFiles(folder, cursor)`, `GetFile`, `ImportPaths(folder, paths)`, `Upload` (client stream, browser only), `Open` (materialize and open), `ListVersions`, `RestoreVersion`, `MarkCurrent`, `Rename`, `Move`, `Delete` (to trash), `ListTrash`, `Restore`, `Compare(a, b)`, `GetDependencies` |
| `TransferService` | `ListTransfers`, `Pause`, `Resume`, `Cancel`, `PauseAll`, `ResumeAll` |
| `AssignmentService` | `Assign(file or doc, assignee, note, status, due)`, `UpdateStatus`, `RequestRedo`, `List(filter)`, `Comment` |
| `BranchService` | `ListBranches`, `GetDiff(branch, path)`, `Merge`, `Discard`, `Rebase`, `ResolveConflict(path, choice or text)` |
| `AgentService` | `ListAgents`, `ConnectAgent(name, tool, local/cloud, scopes, ttl)` → token + config snippet, `RotateToken`, `Disconnect`, `ListRunners` (ACP agents installed on this machine), `StartRun(assignment, runner)`, `CancelRun`, `AnswerPermission(run, request, option)` |
| `DocService` | `ListDocs`, `CreateDoc(folder, markdown?, title?)`, `ImportMarkdown(doc, markdown, mode append/new)`, `ExportMarkdown`, `Rename`, `Delete`, `ListHistory`, `RestoreSnapshot` |
| `SearchService` | `Search(query, filters, mode keyword/semantic/hybrid)` |
| `AuditService` | `List(filter, cursor)`, `Export(csv/jsonl)`, `Verify` (hash chain) |
| `SettingsService` | `GetSettings`, `UpdateDeviceSettings`, `UpdateWorkspacePolicy`, `SetStorageBackend(tier, bucket config)`, `TestStorageBackend` |
| `NotificationService` | `List`, `MarkRead`, `MarkAllRead` |
| `EventService` | `Subscribe(workspace, from_cursor)` (stream) |

Errors use Connect codes (`permission_denied`, `failed_precondition`, `not_found`, `already_exists`, `unavailable`) with an `ErrorDetail { code, message, hint }` the UI shows in a toast. Messages follow the Design.md writing style ("You can't edit this folder. Ask Maya for access.").

### 5.3 The event stream
- On open, the UI calls `GetSnapshot` and gets every entity for the workspace plus `cursor`. Then `Subscribe(from_cursor)` sends every change after it, so nothing is missed between the two calls.
- Event shapes:
  - `Upsert { entity, id, data }` and `Remove { entity, id }` for `file`, `folder`, `transfer`, `assignment`, `branch`, `agent`, `member`, `doc_meta`, `notification`, `audit`, `activity`, `settings`.
  - `Transient` events, which are not stored: `transfer.progress` (throttled to 4 per second per transfer), `sync.status` (online / offline / pending count), `agent.run` (ACP updates), `presence` (who is viewing which file).
- The cursor is the daemon's local event sequence number. If the UI reconnects with a cursor older than the 10,000-event buffer, the daemon answers `RESYNC` and the UI loads a new snapshot.

### 5.4 Frontend services layer (`apps/desktop/src/services/`)

| File | Job |
| :--- | :--- |
| `connection.ts` | Calls `get_daemon_connection` (Tauri) or reads `VITE_DAEMON_URL` (browser dev). Exposes status: starting, ready, stopped |
| `transport.ts` | Connect transport with the bearer token; retry with jitter for `unavailable` |
| `clients.ts` | One typed client per service, from `src/gen` |
| `events.ts` | Snapshot + subscribe loop with reconnect; dispatches events to stores |
| `docsProvider.ts` | Creates a `Y.Doc` + `WebsocketProvider` per open doc; maps awareness to `DocPresence` |
| `dataSource.ts` | Interface every store uses. Two implementations: `daemonSource` (real) and `mockSource` (wraps today's `data/mockData.ts`). `VITE_DEMO=1` picks the mock, so the UI still runs in a plain browser |

### 5.5 Store wiring
- Stores keep their current shape (`types/workspace.ts`), so the pages barely change. The proto messages are mapped to these types in one place (`services/mappers.ts`).
- Each action becomes: optimistic `set(...)` → RPC → on error roll back and `showToast(error.message)`. The confirming `Upsert` event replaces the optimistic copy (matched by a client-generated id sent with the request).
- `tickTransfers` and the `setInterval` in `AppShell` are deleted; progress comes from `transfer.progress` events.
- Display strings (`'12.4 MB'`, `'2 min ago'`, `speed`, `eta`) are formatted in the UI from raw numbers (`sizeBytes`, `updatedAtMs`, `bytesPerSec`). Add those raw fields to the types and keep the display fields as derived values.
- `useDocsStore` keeps the doc list and sync status. `lib/docsSync.ts` stays only for `mockSource`.

### 5.6 Every current UI action and its RPC

| Store action (today) | RPC |
| :--- | :--- |
| `setWorkspace` | `WorkspaceService.SwitchWorkspace` + new snapshot |
| `toggleDriveMounted` | `SettingsService.UpdateDeviceSettings{ syncFolderEnabled }` |
| `updateSettings` | `UpdateDeviceSettings` or `UpdateWorkspacePolicy` (split by field, section 19) |
| `inviteTeammates(emails, role)` | `MemberService.Invite` |
| `connectAgent(...)` / `disconnectAgent` | `AgentService.ConnectAgent` / `Disconnect` |
| `toggleTransferPause`, `cancelTransfer`, `pauseAllTransfers`, `resumeAllTransfers` | `TransferService.*` |
| `assignFile(assignee, note, status)` | `AssignmentService.Assign` |
| `updateAssignmentStatus`, `requestAssignmentUpdate` | `UpdateStatus`, `RequestRedo` |
| `dropMockFile(folder, name)` | `FileService.ImportPaths` (Tauri) or `Upload` (browser) |
| `createFolder`, `setFolderRole` | `FolderService.CreateFolder`, `SetFolderRole` |
| `markFileCurrent` | `FileService.MarkCurrent` |
| `mergeBranch`, `discardBranch`, `rebaseBranch` | `BranchService.Merge`, `Discard`, `Rebase` |
| `markNotificationsRead` | `NotificationService.MarkAllRead` |
| Docs `editDoc` / `appendToDoc` | Yjs updates over the docs socket / `DocService.ImportMarkdown(append)` |
| Docs `createDoc` | `DocService.CreateDoc` |
| Docs `setOnline` (demo button) | Removed in production. Status comes from `sync.status` |
| Home charts, heatmap, storage meter | `WorkspaceService.GetStats` |
| Search page | `SearchService.Search` |
| Audit page | `AuditService.List` |

UI-only state (`sidebarCollapsed`, modals, `toast`, `promoDismissed`) stays local and is saved in `localStorage`.

---

## 6. Identity, workspaces, invites and roles

### 6.1 Concepts
| Concept | What it is |
| :--- | :--- |
| **User** | A person with an account on the relay (`usr_…`) |
| **Device** | One install of `agentdropd` (`dev_…`). Has an Ed25519 signing key and an X25519 key, both in the OS keychain. Signed into one user |
| **Workspace** | The team boundary (`ws_…`). Has a workspace key (WK) and a roster |
| **Folder** | A shared folder (`fld_…`). Has its own folder key (FK). Roles are set per folder |
| **Agent** | A non-human actor (`agt_…`) owned by a workspace. Has scoped tokens; local agents use the device's keys through the daemon |

### 6.2 Sign-in (device-code flow)
1. The UI calls `StartSignIn`. The daemon asks the relay for a device code and opens the system browser at `https://relay/activate?code=ABCD-EFGH`.
2. The person signs in on the relay's web page (Clerk on the hosted relay; any OIDC provider such as Google, Microsoft, Okta or Keycloak when self-hosted).
3. The daemon polls (`PollSignIn`), then registers the device: it creates its key pairs and sends the **public** keys. The relay returns an access token (15 min) and a refresh token (60 days, rotating). Both go into the OS keychain.
4. Offline: the daemon keeps the last roster and keeps working. Only relay calls wait.

### 6.3 Creating a workspace
The device creates the WK and one FK per folder, encrypts each to its own X25519 key, and uploads the roster (`owner = this user`) and the wrapped keys. The relay stores only the wrapped keys.

### 6.4 Inviting the team (`InviteTeamModal`)
1. `Invite(emails, role, folders)` → the relay creates an invite (`inv_…`, 7-day expiry, single use per email) and sends the email (Resend or SMTP, configurable). `CreateInviteLink` gives a shareable `agentdrop://join/<code>` link and a short code to paste, with a role, an expiry and a use limit.
2. The invitee signs in, opens the link, and their device calls `AcceptInvite`. The relay adds them to the roster with the invited role. Status: **Waiting for keys**.
3. **Key hand-off.** The relay cannot do this because it never has the keys. Any online device of a member with Owner or Can edit on that folder receives a `member.needs_keys` push, checks the new device's signature against the roster, and uploads the FK wrapped for the new device. This takes under a second when a teammate is online. Otherwise the UI shows "Ready when a teammate comes online".
4. New devices of an existing user get keys the same way, from the user's other devices first.

### 6.5 Roles (matches `FolderRole`)
| Role | Read | Write files/docs | Assign | Manage access | Connect agents |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Owner | ✔ | ✔ | ✔ | ✔ | ✔ |
| Can edit | ✔ | ✔ | ✔ | — | ✔ (only within its own access) |
| Scoped access | Only listed subfolders | Only listed subfolders | ✔ | — | — |
| Read only | ✔ | — | — | — | — |

Roles are checked in **three places**: the local `core` service (fast, gives a good error), the relay (rejects ops from a device whose user lacks the role), and every receiving daemon (rejects ops whose signer lacks the role at that time in the roster). Removing someone rotates the FKs of every folder they could read (section 9.4).

### 6.6 Agent tokens (`ConnectAgentModal`)
- Format `adk_agt_<26-char random>`. Only its SHA-256 is stored. Fields: agent id, scopes `[{ folder or path prefix, permission: read | append | write | branch_only }]`, expiry (`tokenTtl`: 5m, 1h, 8h, 24h, or "until revoked" for a local tool), and created by.
- **Local agents** (Claude Code, Cursor, Codex on this machine) use the token against `127.0.0.1:3939/mcp`. The daemon does the crypto for them.
- **Cloud sandboxes:** `ConnectAgent(connection = Cloud)` makes a **sandbox credential**: the token plus FKs wrapped to a one-time X25519 key that is inside the credential. `agentdropd --headless --credential <file>` uses it to register a temporary device with only those scopes. The credential expires with the token. Revoking it removes the device and rotates keys if it had write access.
- The "Setup snippet" in the modal is the MCP config for the chosen tool, with the token inserted.

---

## 7. Data model

### 7.1 Files on disk
```text
~/.agentdrop/                         (Windows: %APPDATA%\AgentDrop; set by Tauri's app_data_dir)
├── daemon.db                         accounts, devices, device settings, runners
├── logs/agentdropd-YYYY-MM-DD.log    JSON logs, 7 days kept
└── workspaces/<ws_id>/
    ├── meta.db                       everything for this workspace (7.2)
    ├── chunks/ab/cd/<blake3-hex>     plain chunks (local disk encryption is the OS's job)
    ├── branches/<br_id>/             materialized branch folders for ACP agents
    └── tmp/                          partial downloads, atomic writes
~/AgentDrop/<Workspace>/<Folder>/…    the synced folder people see (section 10)
```
One DB per workspace keeps workspaces isolated, makes "leave workspace" a folder delete, and stops one big workspace from slowing others.

### 7.2 `meta.db` (SQLite, WAL, `foreign_keys=ON`, `busy_timeout=5000`)

Times are Unix milliseconds. Ids are type-prefixed ULIDs (`fil_01J…`).

```sql
-- Roster and access ---------------------------------------------------------
CREATE TABLE members (
  user_id TEXT PRIMARY KEY, name TEXT NOT NULL, email TEXT, initials TEXT,
  workspace_role TEXT NOT NULL,            -- owner | member
  status TEXT NOT NULL,                    -- active | invited | waiting_keys | removed
  joined_at INTEGER
);
CREATE TABLE devices (
  device_id TEXT PRIMARY KEY, user_id TEXT, agent_id TEXT,   -- one of user_id / agent_id
  sign_pub BLOB NOT NULL, box_pub BLOB NOT NULL, name TEXT, platform TEXT,
  revoked_at INTEGER, last_seen INTEGER
);
CREATE TABLE folders (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, description TEXT, owner_id TEXT NOT NULL,
  storage TEXT NOT NULL DEFAULT 'on_demand',   -- on_demand | offline (this device)
  key_epoch INTEGER NOT NULL DEFAULT 1, deleted_at INTEGER, hlc INTEGER NOT NULL
);
CREATE TABLE folder_access (
  folder_id TEXT NOT NULL, actor_id TEXT NOT NULL, actor_type TEXT NOT NULL,  -- human | agent
  role TEXT NOT NULL, path_prefix TEXT NOT NULL DEFAULT '',                   -- for scoped access
  hlc INTEGER NOT NULL, PRIMARY KEY (folder_id, actor_id, path_prefix)
);
CREATE TABLE keys (                        -- unwrapped keys never stored; these are wrapped to this device
  scope TEXT NOT NULL, epoch INTEGER NOT NULL, wrapped BLOB NOT NULL,
  PRIMARY KEY (scope, epoch)               -- scope = 'ws' or folder id
);

-- Files ---------------------------------------------------------------------
CREATE TABLE files (
  id TEXT PRIMARY KEY, folder_id TEXT NOT NULL, path TEXT NOT NULL,   -- path inside folder, '/' separated
  kind TEXT NOT NULL, owner_id TEXT NOT NULL,
  head_version TEXT,                       -- current version id
  status TEXT NOT NULL DEFAULT 'current',  -- current | needs_review | superseded | conflict
  pinned INTEGER NOT NULL DEFAULT 0, deleted_at INTEGER, hlc INTEGER NOT NULL,
  UNIQUE (folder_id, path)
);
CREATE TABLE versions (
  id TEXT PRIMARY KEY, file_id TEXT NOT NULL, parent_ids TEXT NOT NULL,  -- JSON array (merges have two)
  content_hash BLOB NOT NULL,              -- BLAKE3 of the whole plaintext
  size_bytes INTEGER NOT NULL, author_id TEXT NOT NULL, author_type TEXT NOT NULL,
  branch_id TEXT,                          -- NULL = main
  note TEXT, created_at INTEGER NOT NULL, hlc INTEGER NOT NULL
);
CREATE TABLE version_chunks (
  version_id TEXT NOT NULL, seq INTEGER NOT NULL, chunk_hash BLOB NOT NULL,
  offset INTEGER NOT NULL, length INTEGER NOT NULL, PRIMARY KEY (version_id, seq)
);
CREATE TABLE chunks (                      -- local presence and remote state
  hash BLOB PRIMARY KEY, size INTEGER NOT NULL, local INTEGER NOT NULL,
  remote_state TEXT NOT NULL DEFAULT 'none', -- none | uploading | stored
  refcount INTEGER NOT NULL DEFAULT 0, last_used INTEGER
);
CREATE TABLE dependencies (                -- Planfence
  output_version TEXT NOT NULL, source_file TEXT NOT NULL, source_version TEXT NOT NULL,
  how TEXT NOT NULL,                       -- read_by_agent | declared | doc_link
  PRIMARY KEY (output_version, source_file)
);

-- Work ----------------------------------------------------------------------
CREATE TABLE assignments (
  id TEXT PRIMARY KEY, target_type TEXT NOT NULL, target_id TEXT NOT NULL,  -- file | doc | folder
  assigned_by TEXT NOT NULL, assignee_id TEXT NOT NULL, assignee_type TEXT NOT NULL,
  status TEXT NOT NULL,                    -- in_progress | needs_review | approved | redo
  instructions_enc BLOB, due_at INTEGER, run_id TEXT, branch_id TEXT,
  created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, hlc INTEGER NOT NULL
);
CREATE TABLE branches (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, agent_id TEXT, assignment_id TEXT, task TEXT,
  folder_id TEXT NOT NULL, base_snapshot TEXT NOT NULL,   -- hash of the (path → version) map at creation
  status TEXT NOT NULL,                    -- running | ready | conflict | merged | discarded
  written_bytes INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, hlc INTEGER NOT NULL
);
CREATE TABLE branch_entries (              -- the branch's overlay on the base
  branch_id TEXT NOT NULL, path TEXT NOT NULL, version_id TEXT,  -- NULL = deleted on branch
  base_version_id TEXT, PRIMARY KEY (branch_id, path)
);
CREATE TABLE agents (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, handle TEXT NOT NULL UNIQUE, tool TEXT NOT NULL,
  connection TEXT NOT NULL, created_by TEXT NOT NULL, disconnected_at INTEGER, hlc INTEGER NOT NULL
);
CREATE TABLE agent_tokens (
  token_hash BLOB PRIMARY KEY, agent_id TEXT NOT NULL, scopes TEXT NOT NULL,  -- JSON
  expires_at INTEGER, revoked_at INTEGER, last_used INTEGER
);
CREATE TABLE runs (                        -- ACP runs (local to the device that runs them)
  id TEXT PRIMARY KEY, assignment_id TEXT, runner TEXT NOT NULL, branch_id TEXT,
  acp_session TEXT, status TEXT NOT NULL,  -- starting | running | waiting_permission | done | failed | cancelled
  started_at INTEGER, ended_at INTEGER, summary TEXT
);

-- Docs (see Docs-Plan.md) --------------------------------------------------------
CREATE TABLE docs (
  id TEXT PRIMARY KEY, folder_id TEXT NOT NULL, title TEXT NOT NULL, md_path TEXT NOT NULL,
  md_hash BLOB, created_by TEXT NOT NULL, deleted_at INTEGER, updated_at INTEGER NOT NULL, hlc INTEGER NOT NULL
);
CREATE TABLE doc_updates (
  doc_id TEXT NOT NULL, origin_device TEXT NOT NULL, origin_seq INTEGER NOT NULL,
  actor_id TEXT NOT NULL, update_bin BLOB NOT NULL, created_at INTEGER NOT NULL,
  PRIMARY KEY (doc_id, origin_device, origin_seq)
);
CREATE TABLE doc_snapshots (
  doc_id TEXT NOT NULL, version INTEGER NOT NULL, state_bin BLOB NOT NULL,
  state_vector BLOB NOT NULL, label TEXT, created_at INTEGER NOT NULL, PRIMARY KEY (doc_id, version)
);

-- Sync ----------------------------------------------------------------------
CREATE TABLE ops (                         -- every replicated change (section 8)
  origin_device TEXT NOT NULL, origin_seq INTEGER NOT NULL, op_id TEXT NOT NULL UNIQUE,
  scope TEXT NOT NULL, entity TEXT NOT NULL, entity_id TEXT NOT NULL, hlc INTEGER NOT NULL,
  envelope BLOB NOT NULL,                  -- signed, encrypted bytes as sent on the wire
  relay_seq INTEGER,                       -- set when the relay acknowledges
  applied INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (origin_device, origin_seq)
);
CREATE TABLE sync_state (k TEXT PRIMARY KEY, v BLOB);  -- version vector, relay cursor, last pull
CREATE TABLE transfers (
  id TEXT PRIMARY KEY, version_id TEXT NOT NULL, direction TEXT NOT NULL,
  bytes_total INTEGER NOT NULL, bytes_done INTEGER NOT NULL DEFAULT 0,
  have_bitmap BLOB, paused INTEGER NOT NULL DEFAULT 0, state TEXT NOT NULL,  -- queued | active | done | failed | cancelled
  source_stats TEXT, created_at INTEGER NOT NULL, finished_at INTEGER
);

-- Records -------------------------------------------------------------------
CREATE TABLE audit_log (
  id TEXT PRIMARY KEY, at INTEGER NOT NULL, actor_id TEXT NOT NULL, actor_type TEXT NOT NULL,
  action TEXT NOT NULL,                    -- read | write | merge | assign | token | blocked | delete | share
  target TEXT NOT NULL, version_hash TEXT, detail TEXT,
  prev_hash BLOB NOT NULL, hash BLOB NOT NULL   -- hash chain per origin device
);
CREATE TABLE notifications (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL, title TEXT NOT NULL, body TEXT, link TEXT,
  tone TEXT NOT NULL, created_at INTEGER NOT NULL, read_at INTEGER
);
CREATE TABLE activity (                    -- feed on Home; derived from ops, kept 90 days
  id TEXT PRIMARY KEY, at INTEGER NOT NULL, actor_id TEXT, actor_type TEXT,
  verb TEXT NOT NULL, target TEXT NOT NULL, size_bytes INTEGER
);
CREATE TABLE policy (k TEXT PRIMARY KEY, v TEXT NOT NULL, hlc INTEGER NOT NULL);  -- workspace settings

-- Search (section 11.4 and 18) ---------------------------------------------------
CREATE VIRTUAL TABLE fts USING fts5(path, title, body, file_id UNINDEXED, version_id UNINDEXED,
  folder_id UNINDEXED, tokenize = 'porter unicode61');
CREATE TABLE passages (
  id INTEGER PRIMARY KEY, file_id TEXT NOT NULL, version_id TEXT NOT NULL, folder_id TEXT NOT NULL,
  ord INTEGER NOT NULL, heading TEXT, start_line INTEGER, end_line INTEGER, text TEXT NOT NULL,
  model TEXT                               -- embedding model id; NULL = not embedded yet
);
CREATE VIRTUAL TABLE passage_vec USING vec0(
  passage_id INTEGER PRIMARY KEY, folder_id TEXT PARTITION KEY, embedding FLOAT[768] distance_metric=cosine
);
```

`daemon.db` holds: `accounts` (relay URL, user id), `device` (ids, key references in the keychain), `device_settings`, `runners` (detected ACP agents), and `workspaces` (id, name, path of `meta.db`).

### 7.3 Relay (Postgres)

```sql
users        (id, auth_subject UNIQUE, email, name, created_at)
devices      (id, user_id NULL, agent_id NULL, workspace_id NULL, sign_pub, box_pub, name,
              platform, created_at, revoked_at, last_seen)
refresh_tokens (hash PK, device_id, expires_at, rotated_from)
workspaces   (id, name_enc, owner_id, created_at, plan TEXT DEFAULT 'free')   -- plan unused for now
roster       (workspace_id, user_id, workspace_role, status, PRIMARY KEY (workspace_id, user_id))
folder_roles (workspace_id, folder_id, actor_id, role, path_prefix_enc, hlc)
wrapped_keys (workspace_id, scope, epoch, device_id, wrapped, created_by, PRIMARY KEY (...))
invites      (id, workspace_id, email_hash, code_hash, role, folders, uses_left, expires_at, created_by)
ops          (workspace_id, relay_seq BIGSERIAL, origin_device, origin_seq, scope, entity_kind,
              size, envelope BYTEA, received_at, PRIMARY KEY (workspace_id, relay_seq),
              UNIQUE (origin_device, origin_seq))
cursors      (device_id, workspace_id, acked_seq)
blobs        (workspace_id, object_key, size, created_at)        -- managed storage accounting
```

The relay sees: who is in which workspace, folder ids, which device sent an op, op sizes and times. It does **not** see names of workspaces, folders or files, file content, doc text, assignment notes or search data.

---

## 8. Sync engine

### 8.1 The op
Every replicated change is one **op**: "set these fields of this entity".

```text
Envelope {
  op_id         ULID
  workspace_id
  scope         'ws' | folder id            -- which key encrypts it; which role is needed
  entity        file | version | folder | folder_access | assignment | branch | branch_entry |
                agent | doc_meta | doc_update | policy | member | audit
  entity_id
  origin_device, origin_seq                 -- per-device counter, never reused
  hlc           uint64                      -- 48-bit ms time + 16-bit counter
  actor_id, actor_type                      -- person or agent acting through this device
  key_epoch
  body          XChaCha20-Poly1305(FK or WK, protobuf OpBody)   -- the actual fields
  sig           Ed25519(device key, BLAKE3(all fields above))
}
```

Local commit is one SQLite transaction: apply to the tables, insert into `ops`, insert into `audit_log`/`activity` if needed, emit the UI event. Then the sync loop sends it.

### 8.2 How ops merge (deterministic on every device)
| Entity | Rule |
| :--- | :--- |
| Plain fields (names, status, roles, due dates, policy) | Last writer wins **per field**, ordered by `(hlc, origin_device)` |
| Deletes | Tombstone with `deleted_at`. A delete beats edits with a lower HLC. Trash keeps items 30 days (FR-10) |
| File versions | Append-only. Each version names its parent(s). The head is the newest version that no other version descends from. **Two heads = concurrent edits**: keep both, set the file to `conflict`, show "Edited on two devices" with Keep one / Keep both / Merge (text and CSV merge automatically when clean, section 14.2) |
| Assignment status | Last writer wins, but `approved` can only be set by someone other than the assignee (checked on apply) |
| Docs | Yjs updates. They always merge (Docs-Plan.md) |
| Roster and roles | Only valid if signed by a device whose user was Owner at that HLC. Otherwise the op is dropped and logged |
| Audit | Append-only; never merged, only collected |

HLC rules: an op more than 5 minutes ahead of local time is held until the clock catches up and flagged in `doctor`. Receiving an op advances the local HLC.

### 8.3 Talking to the relay
- **Push.** `Relay.Push(ops[])` in batches of up to 256 ops or 1 MB. The relay checks the signature, the device, the role for that scope and entity, and the size limits, then stores the op and returns `relay_seq`. Rejections come back with a reason and are shown in the UI ("Your change to Finance was not saved: you are now Read only").
- **Live.** A WebSocket `wss://relay/v1/live` receives `{workspace, relay_seq}` notices and small ops inline (under 16 KB). Bigger ones are pulled.
- **Pull.** `Relay.Pull(workspace, after_seq, limit)` for catch-up after being offline.
- **Ordering.** `relay_seq` is only a cursor for fast catch-up. Merging uses section 8.2, so ops that arrive in a different order still give the same result.
- **Retention.** The relay keeps ops until every active device has acknowledged them and a snapshot covers them, or for 90 days at most. New devices start from a **workspace snapshot**: an encrypted SQLite export that a member's device uploads every 24 hours or every 10,000 ops.

### 8.4 Talking to peers
- **Discovery.** On a LAN, mDNS (`_agentdrop._udp`, carrying only a random per-session id; peers then prove workspace membership in the QUIC handshake). Over the internet, the relay's rendezvous: devices report their public `ip:port` (seen by the relay over QUIC) and local addresses.
- **Connecting.** `quic-go` with one shared UDP socket per daemon. Both peers send packets to each other's candidates at the same time (UDP hole punching), coordinated by the relay. If this fails within 3 s, traffic goes through the **relay's QUIC forwarder** (encrypted end to end, so the relay only forwards bytes).
- **Authentication.** TLS 1.3 with a self-signed certificate per device, whose key is the device's Ed25519 key. Each side checks the other's public key against the roster.
- **Gossip.** Peers exchange version vectors (`origin_device → highest origin_seq`) and send each other missing ops. This is how two laptops in the same office keep syncing when the internet is down.
- **Streams.** Control (ops, presence), chunks (one stream per request), docs (Yjs updates).

### 8.5 Offline and back
1. Ops pile up in `ops` with `relay_seq IS NULL`. The UI shows **Offline · N changes waiting** (from `sync.status`).
2. LAN peers keep syncing directly if any are around.
3. On reconnect: pull everything after the cursor, apply (section 8.2), then push our pending ops. Show **Synced**.
4. Anything that needs a person (file conflicts, doc blocks both sides rewrote) becomes a notification and a badge, never a silent overwrite.

### 8.6 Real-time budget
| Path | Target (p95) |
| :--- | :--- |
| Local action → UI shows it | < 16 ms (optimistic) / < 50 ms (confirmed) |
| Change → teammate's UI on the same LAN | < 150 ms |
| Change → teammate's UI through the relay | < 400 ms |
| Doc keystroke → teammate's cursor | < 150 ms LAN, < 300 ms relay |

---

## 9. Storage and transfers

### 9.1 Chunking
- FastCDC with min 256 KB, average 1 MB, max 4 MB. Files under 256 KB are one chunk.
- Chunk id = BLAKE3 of the plaintext. Stored at `chunks/ab/cd/<hash>`, written to `tmp/` and renamed (atomic).
- A new version reuses every chunk that already exists, so editing a 2 GB video's metadata uploads a few MB.
- Every chunk read from the network is decrypted and its BLAKE3 checked before it is written.

### 9.2 Encryption
- Remote object key = `BLAKE3-keyed(FK, chunk_hash)`. The bucket cannot link it to content, and dedup still works inside a folder.
- Remote object = `nonce ‖ XChaCha20-Poly1305(chunk key, plaintext)`, chunk key = `BLAKE3-derive(FK, chunk_hash)`.
- Ops use the FK of their scope, or the WK for workspace-level entities.
- Keys are wrapped per device with X25519 sealed boxes and kept in `keys`. The unwrapped key ring lives only in memory.

### 9.3 Storage tiers (the Storage section of Settings)
| Tier | Where chunks live when no peer is online | Credentials |
| :--- | :--- | :--- |
| Local + P2P | Only on members' devices | None |
| Your bucket (S3, R2, B2, MinIO) | The team's bucket | Access key in the keychain of each device that uploads; read access shared to members through the WK-encrypted policy |
| Managed cache | AgentDrop's R2 | The relay issues presigned PUT/GET URLs per chunk; nothing else |

Uploads to a bucket start in the background after a version commits (`remote_state = uploading → stored`). The policy "keep N days in the cache" drives eviction for the managed tier.

### 9.4 Key rotation
Triggered by removing a member, revoking a device or downgrading someone from a folder. A remaining Owner/Can edit device creates `key_epoch + 1`, wraps it for every remaining device, and new data uses it. Old chunks keep the old key (they were already readable by the removed person). **Re-encrypt history** is an optional background job for sensitive folders.

### 9.5 Transfer scheduler (Drops screen)
- A download needs a version's chunk list (from the synced `version_chunks`) and fetches the missing chunks.
- **Sources in order:** LAN peers → WAN peers → bucket → relay forwarder. With `lanFirst` off, the order is by measured speed.
- Up to 16 chunks in flight per transfer, 64 per daemon. A peer that is slow or fails loses its share to other sources.
- Progress is saved as a bitmap every 2 s (`have_bitmap`), so a restart resumes where it stopped.
- `source_stats` holds bytes per source, giving the `sources` bars and the `ChunkGrid` colours in the UI.
- Pause/resume/cancel are RPCs. Cancel keeps the chunks already received (they are reused later) unless disk space is low.
- Bandwidth limits (up/down) are device settings. Defaults: unlimited on LAN, 80% of the measured link otherwise.

### 9.6 On demand and available offline
- Metadata for every file always syncs, so every file appears in the app, in search (by name) and in MCP.
- **On demand** folders: content downloads when a file is opened, read by an agent, or previewed.
- **Available offline** folders: every new version downloads in the background.
- `predictivePrefetch` (Experimental): also download files that are assigned to me, linked from docs I opened, or recently opened by teammates in the same folder.

### 9.7 Garbage collection
Chunks with `refcount = 0` that are not in any version kept by history (default: all versions 30 days, then daily for 90 days, then the head only) are deleted from disk by a daily job. A cache size limit (default 20% of free disk) evicts least-recently-used chunks of **on-demand** files that exist on at least one remote source.

---

## 10. The drive on disk

### 10.1 v1: synced folder (all platforms)
- `~/AgentDrop/<Workspace>/<Folder>/…` holds real files for **Available offline** folders and for on-demand files that have been opened.
- On-demand files that are not downloaded appear only in the app (and in MCP). Showing them as placeholders needs v2.
- **Watcher:** `fsnotify` plus a 5-minute full rescan (Windows can drop events). Changes are debounced 500 ms, then hashed. If the content hash differs from the head, a new version is committed through `core/files`, just like a UI upload.
- **Writer:** downloads write to `tmp/` and rename into place. The watcher ignores events for files it just wrote (by hash).
- **Ignore rules:** a default list (`.DS_Store`, `Thumbs.db`, `~$*`, `*.tmp`, `.git/`, `node_modules/`, `.venv/`, `__pycache__/`) plus `.agentdropignore` files, which use `.gitignore` syntax.
- **Locked files** (Office keeps files open on Windows): retry with backoff, and show "Waiting for Excel to close the file" after 30 s.
- The TopBar "drive mounted" chip means "sync folder on". The setting `mountPath` is the folder.

### 10.2 v2: native placeholders
| OS | API | Notes |
| :--- | :--- | :--- |
| Windows | Cloud Files API (`cfapi.dll`, through `golang.org/x/sys/windows`) | Same mechanism as OneDrive. Works on Home edition |
| macOS | File Provider extension | Needs a small Swift extension in the Tauri bundle, talking to the daemon over XPC or a local socket |
| Linux | FUSE (`hanwen/go-fuse`) | Or the optional NFS mode |

---

## 11. Files, drops, versions and search

### 11.1 Dropping files
1. `ImportPaths(folder, paths)`: the daemon checks the role, runs the guardrails (section 15) on each file, chunks it, and commits a version. Folders are imported recursively, respecting ignore rules.
2. The op goes out at once, so teammates see the new file within the latency budget, marked "Arriving". Its content downloads according to their folder setting.
3. Outgoing transfers appear on the sender's Drops screen while peers or the bucket fetch the chunks.
4. A drop can carry an assignment ("Drop and assign"): one RPC that creates the file and the assignment in one transaction.

### 11.2 Versions
- Each version has an author (person or agent), an optional note, and parents. History shows them, with **Restore** (creates a new version equal to the old one) and **Compare** (text diff for text, side-by-side for images, row diff for CSV).
- `MarkCurrent` sets the file `status = current` and clears Planfence warnings for that file.

### 11.3 File kinds
Detected from extension and magic bytes: `markdown`, `code` (by extension list), `csv`/`tsv`, `pdf`, `deck` (`.pptx`, `.key`), `video`, `folder`, and `other` (add to `FileKind`).

### 11.4 Keyword search (P0)
- Index after a version commits **and** its content is local: name and path always; body text for markdown, code, CSV (header plus the first 10k rows), PDF text (`ledongthuc/pdf`) and docs (their markdown).
- `SearchService.Search` runs FTS5 with BM25, filtered to folders the actor can read, and returns `SearchHit` (file, path, line, snippet with the match).
- Name search covers on-demand files that are not downloaded, since names come with metadata.

---

## 12. Docs

[Docs-Plan.md](Docs-Plan.md) has the editor, screen and doc sync details. This section fixes how they fit the backend.

- **Editor:** Tiptap 3 + Yjs in the UI, with the standard `y-websocket` provider pointed at the daemon's docs socket. No `y-indexeddb` (section 1.2).
- **Daemon:** `internal/ydoc` keeps one in-memory `ygo` document per open doc (closed 5 min after the last client leaves). Each update is stored in `doc_updates`, broadcast to the other local clients, and wrapped in a `doc_update` op for peers and the relay.
- **Markdown file copy:** 1 s after the last change, `ydoc` turns the ProseMirror XML fragment into markdown (its own serializer for the node types in Docs-Plan §6, with golden tests against `@tiptap/markdown` output) and writes `<folder>/<title>.md`. If someone edits that file on disk, the watcher parses it with `goldmark`, compares **top-level blocks** with the current doc, and applies only the changed blocks as one Yjs transaction.
- **Compaction:** after 500 updates or 1 MB, the daemon writes a snapshot (`doc_snapshots`) and a `doc_meta` op pointing to it. Peers can then drop older updates.
- **Presence:** Yjs awareness over the socket and the peer/relay control channel. Agents editing through MCP appear with the robot avatar and the activity "editing".
- **Files inside a doc:** dropping a file into a doc calls `ImportPaths` into the doc's folder `assets/` subfolder and inserts a relative link. The file's dependency on the doc is recorded (`how = doc_link`).
- **Agents and docs:** MCP `doc_read` returns markdown; `doc_append` and `doc_edit` apply changes as Yjs transactions signed by the agent. With "Agents work on branches" (`requireApproval`) on, the change becomes a **suggestion** the doc shows for a person to accept.

---

## 13. Assignments and Planfence

### 13.1 Assignments
- Targets: a file, a doc or a folder. Assignees: a person or an agent (picked with the @-mention form).
- Statuses: `in_progress → needs_review → approved`, plus `redo` from **Ask to redo**. Every change is an op, an activity entry and a notification for the other side.
- Assigning to an agent:
  - **MCP agent:** it sees the task through the `assignments_list` tool and works on it whenever the person next uses that tool.
  - **ACP runner on this machine:** the assignment can be **Run now** (section 17). The run's branch and status are linked to the assignment.
- `due` creates reminder notifications 24 h and 1 h before.

### 13.2 Planfence (stale sources)
- **Recording sources.** While an agent session works on an assignment, every file it reads through MCP or ACP is recorded with its version. When it writes an output, those reads become `dependencies` of the new version (`how = read_by_agent`). People can also link sources by hand (`declared`), and docs link their attachments (`doc_link`).
- **Detecting staleness.** When a new version of a source commits, every output whose dependency points to an older version gets `status = needs_review` and the warning "Built from an older version of `pricing.csv` (updated by Alex 2 h ago)". This is `sourceChangedWarning` in the UI.
- **Clearing it.** **Mark current** (a person decides it is fine), **Ask to redo** (a new assignment run with the new sources), or a new version written from the new sources.
- `planfenceAlerts` turns the notifications on or off; the status badge always shows.

---

## 14. Branches and merging

### 14.1 Copy-on-write branches
- A branch = a base snapshot of a folder (path → version) + an overlay (`branch_entries`). Creating one copies nothing.
- Writes from an agent with `branch_only` permission (or any agent when `requireApproval` is on) go to the agent's branch for that assignment. Its reads see the overlay first, then the base.
- For ACP runs, the branch is **materialized** in `workspaces/<id>/branches/<br_id>/` (files copied from the chunk store only for that folder; large binaries are copied when first read in v2 placeholders, and fully in v1). A watcher turns the agent's file writes into branch versions.
- Status: `running` while the agent works, `ready` when the run ends or the agent calls `branch_submit`, `conflict` if the base changed in a way that cannot merge cleanly, then `merged` or `discarded`.
- The Branches screen gets `changes` (added/modified/deleted with line counts) and `GetDiff` for each path.

### 14.2 Merging
| File type | Method |
| :--- | :--- |
| Text, code, markdown | Three-way merge (diff3, with `sergi/go-diff` underneath) against the branch's base version |
| CSV / TSV / JSONL | Row-level merge by a key column (auto-detected `id`-like column, or the first column; the person can change it) |
| Docs | Already merged by Yjs; branch edits arrive as suggestions |
| Binary | No automatic merge. If both changed: conflict, pick one |

- **Merge:** in one transaction, create new versions on main (parents = main head + branch version), mark the branch merged, add an audit entry. All of this is ops.
- **Rebase:** move the base to the current main and re-run the merge per path; paths that now conflict mark the branch `conflict`.
- **Conflict resolution:** `ResolveConflict(path, ours | theirs | text)`.
- **Discard:** marks the branch discarded. Its versions stay in history for 30 days.

---

## 15. Guardrails and audit log

### 15.1 Guardrails (run before a version or doc update is committed)
| Guard | Behaviour | Setting |
| :--- | :--- | :--- |
| Secret scanner | `gitleaks` detection rules as a library on text files and doc updates. A hit **blocks** the write, logs `blocked`, and tells the author which line and which rule. Owners can allow-list a finding | `secretScanner` |
| PII scanner (P1) | Emails, phone numbers, card numbers (Luhn), national ids; warns by default, can block per folder | workspace policy |
| Bloat blocker | Refuses `node_modules/`, `.venv/`, build caches, and single files over the folder limit (default 5 GB) from agents | always on for agents |
| Circuit breaker | Pauses an agent token if it writes more than 500 MB or 2,000 files in 10 minutes, or deletes more than 50 files. A person must resume it | `circuitBreaker` |

### 15.2 Audit log
- Logged: file read by an agent (one entry per file per session), write, delete, restore, share and role change, invite, token create/revoke/use, merge/discard, blocked writes, sign-in from a new device.
- Each device keeps a hash chain (`prev_hash → hash`). Entries sync as ops, so every member's device holds the full log. `AuditService.Verify` checks the chains.
- Export as CSV or JSONL. Kept for 1 year by default (workspace policy).

---

## 16. MCP server

### 16.1 Transport and auth
- Streamable HTTP at `http://127.0.0.1:3939/mcp` (official Go SDK). Also `agentdropd mcp-stdio --token <token>` for clients that only support stdio; it proxies to the running daemon.
- Auth: `Authorization: Bearer adk_agt_…`. Every tool call is checked against the token's scopes. Calls are rate-limited per token (default 20/s).
- Headless sandboxes run the same server inside the sandbox.

### 16.2 Tools (compact, token-budgeted)
| Tool | What it does | Permission |
| :--- | :--- | :--- |
| `drive_list(path, depth?)` | Folder tree with name, kind, size, status, assignee | read |
| `drive_search(query, mode?, folder?, limit?)` | Hybrid search (section 18). Returns passages with file, lines, version | read |
| `drive_read(path, start_line?, end_line?, max_tokens?)` | Reads a slice. Default budget 4,000 tokens; returns a `next` cursor. CSV gets schema + sample rows; PDF gets page text | read |
| `drive_write(path, content, note?)` | New file or full replacement | write (or branch) |
| `drive_append(path, content)` | Appends (logs, CSV rows) | append |
| `drive_patch(path, edits[] {old, new})` | Exact-match replacements, refused if the file changed since the agent's last read (optimistic check by version) | write (or branch) |
| `drive_status(path)` | Versions, who changed it, Planfence state, assignment | read |
| `branch_create(name, folder)` / `branch_submit(note)` | Explicit branch control | branch_only+ |
| `assignments_list(mine?)` / `assignment_update(id, status, note)` | The agent's task inbox | read / write |
| `doc_read(id or path)` / `doc_append(id, markdown)` / `doc_edit(id, block, markdown)` | Docs as markdown | read / write |
| `context_get(path or assignment)` | A **context card**: the task, the sources and their freshness, recent decisions from linked docs, who to ask | read |

- Resources: `agentdrop://file/<folder>/<path>`, `agentdrop://doc/<id>`, `agentdrop://assignment/<id>`, so clients that support resources can attach them.
- Every call: audit entry, Planfence read tracking, guardrails on writes, branch routing when required.
- Results stay small: no full-file dumps by default, line numbers always included so agents can patch precisely.

---

## 17. ACP agent runner

The [Agent Client Protocol](https://agentclientprotocol.com) lets an app drive a coding agent over stdio with JSON-RPC. AgentDrop is the **client**: it starts the agent, gives it a task, receives its plan and tool calls, answers its permission requests, and serves its file reads and writes.

### 17.1 Runners
- `internal/acp` detects runners at start-up and when Settings → Agents opens: the Claude Code ACP adapter, the Codex ACP adapter, Gemini CLI in ACP mode, or any custom command the person adds (`name`, `command`, `args`, `env`). The exact package names are checked in the phase 0 spike.
- Each runner uses the person's own login for that agent (for example their Claude subscription). AgentDrop never stores those credentials.

### 17.2 A run, step by step
1. **Run now** on an assignment (or `StartRun`). The daemon creates a branch and materializes it (section 14.1), and issues a run-scoped agent token (`branch_only`, the assignment's folder, 8 h).
2. It starts the runner process with the branch folder as its working directory, then sends `initialize` (advertising `fs.readTextFile` and `fs.writeTextFile`; terminal support is off in v1) and `session/new` with `cwd` = the branch folder and `mcpServers` = AgentDrop's MCP endpoint with the run token.
3. It sends `session/prompt` with the assignment instructions and the context card (section 16.2).
4. **Streaming:** each `session/update` (plan steps, messages, tool calls, diffs) becomes an `agent.run` event. The Agents screen shows it live, and the agent's status becomes Working with `currentAssignment`.
5. **Permissions:** `session/request_permission` becomes a notification and an inline card ("Codex wants to run `npm test`: Allow once / Always for this run / Deny"). A workspace policy can auto-allow reads and edits inside the branch. Anything outside the branch is always asked.
6. **Files:** `fs/read_text_file` and `fs/write_text_file` are served from the branch through `core`, so guardrails and Planfence apply. Writes the agent makes directly to disk are caught by the branch watcher.
7. **End:** when the prompt turn finishes, the branch becomes `ready` and the assignment `needs_review`, with the agent's summary as the note. **Cancel** sends `session/cancel` and answers pending permission requests as cancelled, as the protocol requires.
8. **Limits:** max run time (default 2 h), max concurrent runs (default 2), and the circuit breaker. Process stdout/stderr go to the run log.

### 17.3 Why both MCP and ACP
| | MCP | ACP |
| :--- | :--- | :--- |
| Who starts the agent | The person, in their own tool | AgentDrop, on an assignment |
| What AgentDrop provides | Tools to read and write the drive | The task, a branch folder, permission answers, live progress |
| Good for | "Work with the drive while I code" | "Hand this task to an agent and review the result" |

---

## 18. Semantic index (vector DB)

Goal: agents (through MCP) and people (through Search) can ask questions in plain language and get the right passages from files and docs, then talk about them.

### 18.1 Pipeline
1. **Trigger:** a version commits and its content is local, or a doc's markdown file is written. Work goes to a queue table with retries; it runs at low priority and pauses on battery below 20%.
2. **Extract:** markdown and docs (headings kept), code (split by top-level functions using simple per-language rules, then by size), CSV (header + groups of rows, each rendered as `column: value`), PDF (page text), plain text.
3. **Split into passages** of about 400–600 tokens with 15% overlap, never across a heading. Store in `passages` with line ranges.
4. **Embed** with the workspace's embedder:
   - **Local (default):** Ollama at `127.0.0.1:11434` with an embedding model (for example `nomic-embed-text`, 768 dimensions). Settings shows "Install Ollama" when it is missing; without it, search stays keyword-only.
   - **API (opt-in per workspace):** OpenAI, Voyage or another provider with the team's key. Settings warns that passage text is sent to that provider.
5. **Store** in `passage_vec` (sqlite-vec `vec0`, cosine, partitioned by `folder_id`). The model id is saved per passage; changing the model re-embeds in the background.
6. **Delete:** when a version stops being the head, its passages are replaced.

### 18.2 Querying
- **Hybrid search:** FTS5 BM25 top 50 + vector top 50 (only partitions the actor can read) → reciprocal rank fusion → top N. Optional re-ranking later.
- Each hit includes file, path, line range, version, heading and freshness (current or stale by Planfence), so the agent can cite and then call `drive_read`.
- **MCP:** `drive_search(mode = "semantic" | "hybrid")` and `context_get` use it. The agent (Claude, Codex…) does the reasoning and the conversation; AgentDrop provides the retrieval. This keeps model costs with the person's own agent.
- **In-app "Ask" (later):** a panel on Search and Docs that sends the top passages and the question to a model the workspace configured, and answers with citations.

### 18.3 Privacy
- Vectors and passages are **local to each device** and never synced. Each device indexes only what it can decrypt and has downloaded.
- Option for later: sync encrypted vectors between members to save work on big workspaces.

---

## 19. Settings and notifications

### 19.1 Where each setting lives
| Setting (`AppSettings`) | Scope | Who can change it |
| :--- | :--- | :--- |
| `launchAtLogin`, `showTrayHud`, `mountPath`, `autoMount`, `lanFirst`, `predictivePrefetch`, `hideSuperseded`, `notifyTransfers`, `notifyAssignments`, `notifyStale` | This device (`daemon.db`) | The person |
| `storageTier`, `bucket` | Workspace policy (op, WK-encrypted) | Owner |
| `secretScanner`, `circuitBreaker`, `planfenceAlerts`, `requireApproval`, `tokenTtl` | Workspace policy | Owner |
| `mcpEndpoint` | This device (read-only display of the actual address) | — |

`launchAtLogin` is applied by Tauri's autostart plugin; the daemon tells Rust when it changes.

### 19.2 Notifications
- Created by the daemon from ops and runs: assigned to you, needs your review, source changed, transfer done or failed, someone joined, a permission request from an agent run, a blocked write, a conflict.
- Stored in `notifications`, sent to the UI as events, and shown as OS notifications through Tauri when the window is not focused (respecting the `notify*` settings).

---

## 20. Security model

| Threat | Defence |
| :--- | :--- |
| A web page calls the local daemon | Session token, `Origin` and `Host` checks, `127.0.0.1` only |
| Another local process reads the token | Token passed over stdin, kept in memory; MCP needs separate agent tokens |
| The relay or bucket is breached | Only encrypted content and names; signatures stop forged ops |
| A removed member keeps access | Roster check on every op; key rotation; device revocation |
| A stolen laptop | OS disk encryption; keys in the OS keychain; **Revoke device** from another device rotates keys |
| An agent goes wild | Scoped tokens, branches, circuit breaker, bloat blocker, audit, short TTLs |
| An agent leaks secrets | Secret scanner before sync; audit of every agent read |
| Malicious file content | Docs render without raw HTML (Design.md); files are never executed by AgentDrop; PDF parsing runs with time and memory limits |
| Prompt injection inside drive files reaching an ACP agent | Permission requests for anything outside the branch; runs cannot change roles, tokens or settings (those RPCs are not exposed through MCP) |
| Replay of old ops | `(origin_device, origin_seq)` must be new; signatures cover it |
| Supply chain | Pinned Go and npm dependencies, `govulncheck` and `pnpm audit` in CI, signed release builds, signed updater manifests |

A security review before the first external beta covers the local API, the crypto design and the relay.

---

## 21. Reliability, performance and observability

### 21.1 Reliability
- SQLite WAL, `synchronous=NORMAL`, checkpoint every 1,000 pages; a nightly `VACUUM INTO` backup of each `meta.db` (kept 3 days).
- All file writes are atomic (temp file + rename + fsync on the directory where needed).
- Each subsystem runs as a supervised goroutine group; a crash restarts only that subsystem and creates a notification.
- `agentdropd doctor` prints: versions, DB integrity check, clock skew, relay reachability, NAT type, peers, disk space, watcher health, Ollama status. The UI's **Help → Send report** bundles this with the last logs (no file content).
- Protocol versioning: every handshake sends `protocol`; the relay supports the current and previous version, and the UI tells people to update when needed.

### 21.2 Performance targets
| Metric | Target |
| :--- | :--- |
| Daemon cold start to `ready` | < 1.5 s |
| Idle daemon memory / CPU | < 150 MB / < 1% |
| Chunk + hash speed | ≥ 400 MB/s on a recent laptop |
| LAN transfer | ≥ 80% of link speed |
| `GetSnapshot` for 50k files | < 300 ms |
| Keyword search over 100k files | < 100 ms |
| Hybrid search | < 300 ms (excluding embedding the query) |

### 21.3 Observability
- Daemon: `log/slog` JSON logs, local metrics shown in `doctor`. Anonymous usage stats and crash reports are **opt-in** (Privacy settings).
- Relay: OpenTelemetry traces, Prometheus metrics (ops/s, push latency, rejections, WebSocket connections, forwarded bytes), structured logs without content (there is none to log).

---

## 22. Build, packaging and deployment

### 22.1 Code generation
`buf generate` → Go (`internal/gen`) with `connect-go`, and TS (`apps/desktop/src/gen`) with `@bufbuild/protoc-gen-es`. `sqlc generate` for both databases. `scripts/gen.sh` runs all three; CI fails if the generated files differ from the committed ones.

### 22.2 Sidecar build
`scripts/build-sidecar.ps1` / `.sh` builds `cmd/agentdropd` with `CGO_ENABLED=0` for the Rust target triple and writes `apps/desktop/src-tauri/binaries/agentdropd-<triple>[.exe]`. `tauri.conf.json` gets `"bundle": { "externalBin": ["binaries/agentdropd"] }`, and `beforeDevCommand` / `beforeBuildCommand` run the sidecar build first.

### 22.3 Releases
- CI (GitHub Actions) builds Windows (x64, arm64), macOS (universal) and Linux (x64, arm64). Windows builds are code-signed, macOS builds signed and notarized.
- The headless daemon is published as plain binaries and a container image (`ghcr.io/…/agentdropd`) for E2B, Modal and Docker.

### 22.4 The relay
- One container + Postgres. `deploy/relay/docker-compose.yml` is the self-hosting path ("set it up for your team"): set `RELAY_URL`, `DATABASE_URL`, the auth provider (`AUTH=clerk|oidc` + its settings), the email provider, and optionally the managed bucket.
- Ports: 443/TCP (HTTPS + WSS) and 443/UDP (QUIC rendezvous and forwarding).
- Scale: the relay is stateless apart from Postgres and in-memory peer presence; for more than one instance, presence moves to Postgres `LISTEN/NOTIFY` (or Redis).
- Hosted: Fly.io or a VM in two regions to start; managed Postgres with point-in-time recovery.
- Desktop setting "Relay server" (Settings → Account) lets a team point the app at its own relay.

---

## 23. Testing

| Level | What | Tools |
| :--- | :--- | :--- |
| Unit | Chunker, crypto, HLC, version vectors, merge rules, diff3, CSV merge, markdown ⇄ ProseMirror, guardrails, token scopes | `go test`, table tests, golden files |
| Property | Random op sequences applied in random orders on 3 replicas always end equal; Yjs updates from JS and `ygo` converge | `pgregory.net/rapid`, a Node script producing updates |
| Fuzz | Envelope decoding, protobuf frames, markdown parser, CSV merge | `go test -fuzz` |
| Integration | 3 daemons + relay + MinIO in Docker: invite, key hand-off, drops, offline edits, conflicts, branch merge, key rotation | `docker compose`, Go test harness |
| Network chaos | Packet loss, 300 ms latency, relay down, LAN-only | `toxiproxy`, `tc netem` |
| Frontend | Store reducers with the event stream; `mockSource` keeps UI tests working | Vitest |
| End to end | The real app: sign in, drop, assign, run an ACP agent on a fixture runner, merge | Playwright against the Vite build + daemon; `tauri-driver` on Windows/Linux |
| MCP / ACP | Recorded sessions with Claude Code, Codex, Gemini replayed in CI; a fake ACP agent for deterministic tests | Go test harness |
| Performance | Benchmarks for chunking, snapshot, search; transfer throughput on a LAN rig | `go test -bench`, nightly |

Release gate: every level green, no open high-severity security issue, and an upgrade test from the previous release's DB.

---

## 24. Phases

Each phase ends with something that works end to end. Durations assume one or two engineers working with coding agents.

### Phase 0: Spikes (1 week)
Prove the risky parts before building on them. Each spike is a small program in `spikes/` with a short written result.
1. `ncruces/go-sqlite3` + `sqlite-vec` + FTS5 in one DB, cross-compiled for Windows, macOS and Linux without CGo.
2. `reearth/ygo` ⇄ Yjs 13.6: updates produced by Tiptap apply in Go and back; read the XML fragment and write markdown.
3. `quic-go` hole punching between two NATs with the relay coordinating, plus the relay forwarding fallback.
4. MCP Go SDK Streamable HTTP server used by Claude Code, Cursor and Codex.
5. `coder/acp-go-sdk` client driving the Claude Code and Codex ACP adapters: `session/new` with `mcpServers`, permissions, file read/write.
6. `fsnotify` reliability on Windows 11 with 10k files and Office documents.

**Done when:** every spike passes or has a chosen fallback written into this plan.

### Phase 1: Daemon core and real local data (2 weeks)
- `go.mod`, `cmd/agentdropd`, `internal/app`, `internal/db` (migrations for `daemon.db` and `meta.db`), `proto/` + codegen.
- `internal/api`: Connect server, token and Origin middleware, `EventService.Subscribe`, `GetSnapshot`.
- `core/workspace`, `core/files` (import, versions, trash), `storage/chunk`, `core/assign`, `core/settings`, `core/audit`, `core/notify`, keyword search (FTS5).
- Tauri: sidecar spawn with the stdin token, `get_daemon_connection`, restart, CSP, drag-drop paths.
- Frontend: `src/services/*`, `dataSource` with `daemonSource` and `mockSource`, stores wired (section 5.6), raw size/time fields, `tickTransfers` removed.

**Done when:** on one machine, folders, drops, versions, assignments, settings, search and the audit log are real, survive restarts, and update live in two windows. `VITE_DEMO=1` still runs the mock UI.

### Phase 2: Synced folder (1 week)
- `internal/fsync`: watcher, writer, ignore rules, locked-file handling, rescan. "Sync folder on/off" in the TopBar.

**Done when:** editing a file in Explorer creates a version in the app within 1 s, and restoring a version in the app updates the file on disk.

### Phase 3: Relay, accounts, workspaces and invites (2 weeks)
- `cmd/agentdrop-relay`: device-code sign-in (Clerk + OIDC), devices, roster, invites with email, wrapped keys, Postgres schema, Docker compose.
- Daemon: `storage/crypt` (keys, wrap/unwrap, rotation), `SessionService`, `MemberService`, key hand-off.
- UI: sign-in screen (Design.md pattern G style, serif title), invite modal wired, Settings → Account (relay URL, devices), Settings → Team (members, roles, pending keys).

**Done when:** person A creates a workspace and invites B by email; B signs in on another machine, joins, gets the keys, and sees exactly the folders their role allows.

### Phase 4: Sync engine and transfers (3 weeks)
- `sync/oplog` (envelope, HLC, version vectors, apply rules), `sync/relayclient` (push, pull, live), `sync/peer` (mDNS, QUIC, hole punching, gossip, forwarding).
- `storage/transfer` scheduler with sources and resume; `storage/remote` S3/R2 and managed presigned adapter; Storage settings with **Test connection**.
- Conflict handling for files; offline queue and `sync.status`.

**Done when:** two machines on different networks see each other's drops, renames, assignments and role changes within 400 ms; a 5 GB file transfers P2P with resume after a reboot; with both offline from the internet but on one LAN, they still sync; a conflict shows both versions; bucket tier works with MinIO and R2.

### Phase 5: Docs on the real engine (2 weeks)
Docs-Plan phases 1–3 on this backend: Tiptap 3 + Yjs in the UI, `internal/ydoc`, docs socket, markdown file copy both ways, snapshots, presence, history, doc ops through sync.

**Done when:** two people edit the same doc live across networks; one goes offline, both edit, and on reconnect nothing is lost and both-edited blocks are highlighted; editing the `.md` file on disk updates the doc.

### Phase 6: Branches, Planfence, guardrails (2 weeks)
- `core/branch`, `internal/merge` (diff3, CSV/JSONL rows), Branches screen wired (diff, merge, rebase, discard, resolve).
- Planfence dependency recording and stale detection; Mark current / Ask to redo.
- `internal/guard`: gitleaks rules, bloat blocker, circuit breaker; `blocked` audit entries.

**Done when:** an agent's writes land on a branch, a person merges them with a clean three-way merge, a CSV conflict resolves by rows, a source update flags the output as stale, and a pasted AWS key is blocked before it syncs.

### Phase 7: MCP server (1.5 weeks)
- `internal/mcp` with every tool in section 16.2, token scopes, budgets, audit, Planfence tracking, branch routing. `mcp-stdio` mode.
- Connect Agent modal produces working configs for Claude Code, Cursor, Codex and Claude Desktop. Agents screen shows live token use and last seen.

**Done when:** Claude Code connected through the modal can search, read slices, write to a branch and update its assignment, and every call shows in the audit log.

### Phase 8: ACP agent runner (1.5 weeks)
- `internal/acp`: runner detection and custom runners, process supervision, branch materialization, the client handlers (`fs/*`, `session/request_permission`, `session/update`), limits.
- UI: **Run now** on assignments, a live run panel on the Agents screen, permission cards in notifications.

**Done when:** "Run now" on an assignment starts Codex or Claude Code in a branch, the run streams live, a permission request is answered from the UI, and the result lands as a branch ready for review.

### Phase 9: Semantic index and RAG tools (1.5 weeks)
- `internal/index`: extract, split, queue, Ollama and API embedders, `sqlite-vec`, hybrid search, re-embed on model change.
- `drive_search` semantic/hybrid, `context_get` with retrieved decisions; Search screen toggle "Keyword / Meaning".

**Done when:** "where did we decide the Q4 launch date?" through MCP returns the right doc passage with its line range, only from folders the agent may read, in under 300 ms.

### Phase 10: Hardening and beta (2 weeks)
Native placeholders on Windows (Cloud Files API) first, auto-update, signing and notarization, `doctor` and Send report, chaos and performance runs, security review, migration and upgrade tests, self-hosting guide.

**Done when:** the release gate in section 23 passes and five outside teams run it for a week without data loss.

---

## 25. Risks and open questions

| Risk | Mitigation |
| :--- | :--- |
| `ygo` misses a Yjs feature Tiptap uses | Spike in phase 0; fallback `Deln0r/ygo`; last resort: treat updates as opaque in Go and have the UI write the markdown copy |
| Hole punching fails on strict NATs (some corporate networks, mobile hotspots) | Relay forwarding always works; measure the direct rate in beta |
| Key hand-off waits for an online member | Clear "Waiting for a teammate" state; owners can keep an always-on headless device as a "key keeper" |
| Windows file watching misses events | Periodic rescan; v2 Cloud Files API |
| ACP adapters change quickly | Pin versions per runner; the fake-agent test suite catches breaking changes |
| Local embeddings need Ollama | Keyword search works without it; consider bundling a small ONNX embedder later |
| SQLite through WASM (`ncruces`) is slower than native | Benchmarks in phase 0; `mattn/go-sqlite3` with CGo is the fallback, at the cost of harder cross-compiling |
| E2E encryption blocks server-side features (web app, server search) | Accepted for now; a web app later would run the daemon logic in the browser |

**Open questions**
1. Hosted relay sign-in: Clerk (fast to ship) or plain OIDC only (one path for hosted and self-hosted)?
2. Should agents with `write` permission ever skip branches when `requireApproval` is off, or should agent writes always be branches?
3. Default embedding model and dimension (768 assumed in the schema; changing it later is a re-index).
4. History retention defaults for very large media folders.

---

## 26. Sources

- Agent Client Protocol: [file system methods](https://agentclientprotocol.com/protocol/file-system), [Go SDK (coder/acp-go-sdk)](https://github.com/coder/acp-go-sdk)
- MCP: [official Go SDK releases](https://github.com/modelcontextprotocol/go-sdk/releases)
- Yjs in Go: [Yjs ports to other languages](https://docs.yjs.dev/ecosystem/ports-to-other-languages), [reearth/ygo](https://pkg.go.dev/github.com/reearth/ygo), [Deln0r/ygo](https://github.com/Deln0r/ygo)
- Vectors in SQLite: [sqlite-vec Go bindings (CGo and ncruces WASM)](https://github.com/asg017/sqlite-vec-go-bindings), [chromem-go](https://beta.pkg.go.dev/github.com/philippgille/chromem-go) (considered, not chosen: in-memory, separate from SQLite)
- NAT traversal: [iroh hole punching](https://docs.iroh.computer/concepts/holepunching), [libp2p connectivity](https://docs.libp2p.io/docs/standalone-connectivity/)
