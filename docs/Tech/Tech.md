# AgentDrop — Technical Architecture (`Tauri v2 + React + Go Sidecar`)

> **Architecture Choice:** **Tauri v2** (native desktop shell & system tray) + **React / TypeScript / Vite** (UI) + **Go Daemon Sidecar** (P2P chunking, local NFS drive mount, MCP server, CoW branching, and S3/R2 sync).
> **Why:** One Go binary powers both the desktop sidecar and headless Linux cloud sandboxes (E2B, Modal, Docker), giving us a 2–4 week MVP path with rock-solid concurrency, gRPC, and S3 support.

---

## 1. High-Level System Architecture

```text
+-------------------------------------------------------------------------+
|                        Desktop App (Tauri v2)                           |
|  +---------------------------+     +---------------------------------+  |
|  |   React + Vite + TS UI    |     |     Tauri Rust Shell (Tray)     |  |
|  |  - Drive Explorer & HUD   |     |  - Spawns & monitors Go Sidecar |  |
|  |  - Branch / Conflict UI   |     |  - OS Tray, Auto-Update, Alerts |  |
|  +-------------+-------------+     +----------------+----------------+  |
|                | WebSocket / Connect-RPC (localhost)|                   |
|                v                                    v                   |
|  +-------------------------------------------------------------------+  |
|  |                     Go Sidecar Daemon (`agentdropd`)              |  |
|  |  - Embedded MCP Server (`mcp-go`) -> Claude Code, Cursor, Codex   |  |
|  |  - Local Loopback NFS (`go-nfs`) -> Native Mac/Win/Linux Mount    |  |
|  |  - Chunking Engine (`fastcdc-go` + `blake3`)                      |  |
|  |  - Metadata & CoW Tree (`modernc.org/sqlite` + `Planfence`)       |  |
|  |  - Storage Adapter (Local Disk | BYO S3/R2 | Managed S3/R2)       |  |
|  |  - P2P Swarm Transport (`quic-go` + `connectrpc`)                 |  |
|  +---------------------------------+---------------------------------+  |
+------------------------------------|------------------------------------+
                                     | QUIC (P2P) / HTTPS (S3/R2)
          +--------------------------+--------------------------+
          v                                                     v
+------------------------+                         +------------------------+
|  Teammate Desktop App  |                         |  Cloud Sandbox (Linux) |
|  (`agentdropd` peer)   |                         |  `agentdropd --headless`
+------------------------+                         +------------------------+
```

---

## 2. Exact Tech Stack & Packages

### A. Desktop Shell & Frontend
- **Tauri v2 (`@tauri-apps/api`, `@tauri-apps/cli`)**:
  - Lightweight native window, system tray HUD, OS notifications, and `externalBin` sidecar lifecycle management.
- **React 19 + TypeScript + Vite**:
  - **UI & Styling**: Tailwind CSS + shadcn/ui (or Lucide icons).
  - **State & Realtime**: `zustand` + `@connectrpc/connect-web` (or WebSocket JSON-RPC) streaming live transfer speeds, active agent sessions, and conflict events from `agentdropd`.

### B. Go Core Daemon (`agentdropd`)
| Subsystem | Go Package | Purpose |
| :--- | :--- | :--- |
| **QUIC P2P Transport** | `github.com/quic-go/quic-go` | Multiplexed, encrypted, low-latency chunk streams over the internet between peers & sandboxes. |
| **Chunking (CDC)** | `github.com/jotfs/fastcdc-go` | Fast Content-Defined Chunking (~4KB–4MB variable blocks) for deduplicated delta syncs. |
| **Cryptographic Hashing** | `github.com/zeebo/blake3` | Ultra-fast SIMD-accelerated BLAKE3 hashing for content-addressed chunk IDs & on-the-fly verification. |
| **Driverless Local Mount** | `github.com/willscott/go-nfs` | Pure-Go local loopback NFSv3 server so macOS, Linux, and Windows mount the drive natively without kernel extensions (`macFUSE` / `WinFsp`). |
| **Embedded MCP Server** | `github.com/mark3labs/mcp-go` | Compact, token-budgeted MCP server (Streamable HTTP / SSE / stdio) exposing `drive_search`, `drive_read_slice`, `drive_write`, `drive_patch`, `drive_branch`, `drive_status`. |
| **RPC & Delta Sync** | `connectrpc.com/connect` | Type-safe gRPC / Connect-RPC API between React UI, Go daemon, and remote sync relays. |
| **Object Storage (S3/R2)** | `github.com/aws/aws-sdk-go-v2` | Unified S3-compatible client for BYO-S3/R2 buckets and managed cloud edge cache. |
| **Embedded Metadata DB** | `modernc.org/sqlite` | Pure-Go CGo-free SQLite storing inodes, version DAGs, CoW branch pointers, and `Planfence` causal provenance. |
| **Text / CSV Merge** | `github.com/sergi/go-diff` | Three-way text diff/merge + custom key/row-level `.csv`/`.jsonl` merger. |

---

## 3. Repository Structure

```text
AgentDrop/
├── docs/
│   ├── agent_drive_prd.md          # Product requirements & market research
│   └── Tech.md                     # This technical specification
├── apps/
│   └── desktop/                    # Tauri v2 + React + Vite app
│       ├── src/                    # React UI (Tray HUD, Explorer, Branches)
│       ├── src-tauri/
│       │   ├── tauri.conf.json     # Configures `externalBin: ["binaries/agentdropd"]`
│       │   ├── binaries/           # Target-triple Go binaries for bundling
│       │   └── src/main.rs         # Spawns/kills Go sidecar & tray menu
├── cmd/
│   └── agentdropd/
│       └── main.go                 # Entrypoint: `--desktop` (sidecar) or `--headless` (sandbox)
├── internal/
│   ├── chunker/                    # FastCDC + BLAKE3 chunk store & verifier
│   ├── sync/                       # QUIC P2P swarm + S3/R2 hybrid fetcher
│   ├── vfs/                        # `go-nfs` loopback mount + byte-range cache
│   ├── mcp/                        # `mcp-go` compact tool server
│   ├── merge/                      # OCC revision checks, CSV row merge, 3-way text merge
│   ├── branch/                     # Copy-on-Write (CoW) workspace branches & Planfence
│   └── store/                      # SQLite metadata, ACLs, scoped tokens, audit log
├── proto/                          # Protobuf definitions for Connect-RPC
├── go.mod
└── package.json
```

---

## 4. Core Data & Sync Flows

### 4.1 BitTorrent-Style Chunked Transfer (`FastCDC + BLAKE3 + QUIC`)
1. **Write Path**: When a file is saved (via NFS mount, MCP, or local folder), `fastcdc-go` splits it into content-defined chunks and hashes each with `blake3`.
2. **Local-First Free Tier**: Chunks are written to `~/.agentdrop/chunks/<blake3_prefix>/<hash>` and indexed in SQLite. No cloud upload is required for local/P2P sync.
3. **Swarm Read Path**: When a peer or cloud sandbox requests a file (or byte range):
   - It fetches the **Chunk Manifest** (list of BLAKE3 hashes + offsets) via Connect-RPC.
   - It requests missing chunks **in parallel** over `quic-go` from online LAN/WAN peers first, falling back to BYO-S3 / Managed R2 if peers are offline.
   - Every received chunk is verified against its `blake3` hash before hitting disk or the NFS read buffer.

### 4.2 Tauri Sidecar Lifecycle & IPC
1. Tauri (`src-tauri/src/main.rs`) starts `agentdropd --desktop --port <ephemeral_port> --token <session_secret>`.
2. `agentdropd` binds:
   - `127.0.0.1:<port>`: Connect-RPC + WebSocket for the React UI.
   - `127.0.0.1:2049` (or dynamic): Local `go-nfs` mount point (`~/AgentDrop` on macOS/Linux, `Z:\` or UNC on Windows).
   - `127.0.0.1:3939/mcp`: Local MCP Streamable HTTP endpoint for Cursor, Claude Code, and local agents.
3. On app quit, Tauri sends `SIGTERM` / graceful shutdown RPC so `agentdropd` flushes SQLite WAL and unmounts cleanly.

### 4.3 Headless Sandbox Mode (`agentdropd --headless`)
- The exact same Go binary compiles for `linux/amd64` and `linux/arm64` (`CGO_ENABLED=0`).
- Inside E2B, Modal, or Docker:
  ```bash
  agentdropd --headless --token <scoped_sandbox_token> --branch task-42 --mount /workspace/drive
  ```
- Cloud agents get instant CoW branch isolation, byte-range chunk streaming, and scoped folder permissions without installing Tauri.

---

## 5. Cross-Platform Build Pipeline

Because Tauri bundles the Go sidecar via `externalBin`, the build script compiles `agentdropd` with the exact Rust target triple before running `tauri build`:
- Windows: `GOOS=windows GOARCH=amd64 go build -o apps/desktop/src-tauri/binaries/agentdropd-x86_64-pc-windows-msvc.exe ./cmd/agentdropd`
- macOS (Apple Silicon): `GOOS=darwin GOARCH=arm64 go build -o apps/desktop/src-tauri/binaries/agentdropd-aarch64-apple-darwin ./cmd/agentdropd`
- Linux: `GOOS=linux GOARCH=amd64 go build -o apps/desktop/src-tauri/binaries/agentdropd-x86_64-unknown-linux-gnu ./cmd/agentdropd`

---

## 6. MVP Implementation Order (Weeks 1–4)
1. **Week 1:** `internal/chunker` (`fastcdc-go` + `blake3`) + `internal/store` (SQLite metadata + OCC revisions) + `internal/merge` (CSV & 3-way text).
2. **Week 2:** `internal/mcp` (`mcp-go` 6-tool server) + `internal/branch` (CoW branching + `Planfence` `derived_from` checks).
3. **Week 3:** `internal/vfs` (`go-nfs` local mount) + `internal/sync` (`quic-go` P2P chunk transfer + `aws-sdk-go-v2` S3/R2 adapter).
4. **Week 4:** `apps/desktop` (Tauri v2 sidecar wiring, system tray HUD, React live transfer/branch UI) + headless Linux sandbox binary.
