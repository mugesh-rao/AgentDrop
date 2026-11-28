# AgentDrop: Product Requirements Document

> **AgentDrop** is a real-time, P2P + cloud-hybrid shared workspace where **remote teams** (Marketing, Finance, Legal, Operations, Engineering) and their **AI agents** work in the same live, encrypted folders.
>
> **Stack:** Tauri v2 + React/TypeScript/Vite + Go sidecar (`agentdropd`) + hosted Go coordinator/relay

## Contents

1. [Research and user pain points](#1-research-and-user-pain-points)
2. [Differentiation strategy](#2-differentiation-strategy)
3. [Product requirements and features](#3-product-requirements-and-features)
4. [High-value features to build on top](#4-high-value-features-to-build-on-top)
5. [Technical architecture](#5-technical-architecture)
6. [Recommended hybrid storage tiers](#6-recommended-hybrid-storage-tiers)
7. [Pricing and go-to-market](#7-pricing-and-go-to-market)

---

## 1. Research and user pain points

### 1.1 Academic research (arXiv, 2025–2026)

| Finding | What the research says | What we build from it | Source |
| :--- | :--- | :--- | :--- |
| **Governed shared memory** | Multi-agent memory fails in four predictable ways: unauthorized leakage, stale propagation, contradiction persistence and provenance collapse. | Scoped retrieval, supersession over time, provenance tracking, policy-governed sharing | arXiv:2606.24535 |
| **Filesystem-based memory** | A structured Markdown directory tree, with separate management, search and execution roles, roughly halves search cost as memory grows compared with flat dumps. | Folder-first workspace with fast search | arXiv:2607.26637 |
| **"Fresh Memory, Stale Plans"** | During handoffs, Agent B reads newly updated files while executing an old plan built from an earlier version. | Planfence: bind each plan or output to the exact input versions it came from | arXiv:2609.03340 |
| **Evolving state and supersession** | Without explicit `current` vs. `superseded` links, agents retrieve outdated facts with new ones and take contradictory actions. | File status metadata; search shows current truth by default | arXiv:2608.19652, arXiv:2605.20563 |

*These citations come from earlier drafts and have not been independently verified.*

### 1.2 Real user pain points

Synthesized from developer and remote-team threads on Reddit (`r/AI_Agents`, `r/ClaudeAI`, `r/mcp`, `r/cursor`, `r/VibeCodersNest`), Hacker News, X/Twitter and GitHub. Unauthenticated search did not surface direct LinkedIn posts.

#### Pain 1: Legacy cloud drives break under agents and large files
*Google Drive, Dropbox, OneDrive, Notion*

- **Built for one human uploading:** they struggle with large creative and video files.
- **Slow sync and disk bloat:** teams cannot wait 40 minutes for a 20 GB video folder, and it should not consume 20 GB on every teammate's SSD.
- **Conflicted-copy chaos:** concurrent writes from two or more people or agents overwrite changes or create `(conflicted copy)` duplicates instead of merging.
- **Rate limits and latency:** recursive folder scans by agents trigger `HTTP 429` errors and severe latency spikes.

**Solved by:** FR-1, FR-3, FR-4, FR-5

#### Pain 2: Disconnected AI and sandbox workflows
- Marketing runs AI copy and video tools, Finance runs spreadsheet and audit agents, Engineering runs coding agents, and each works in a silo.
- Handoffs need manual zipping, Slack attachments or brittle APIs.

**Solved by:** FR-2, FR-3

#### Pain 3: No live visibility or ownership
- Files silently appear, or silently fail to sync.
- Nobody can see who is sending what, who owns it or what each agent is doing.
- Remote teams need a live activity and assignment inbox.

**Solved by:** FR-2

#### Pain 4: The stale world and merge tax
*Claude Code, Cursor, Codex*

- Even with Git worktrees, if Agent A merges a schema change at 10:00, Agent B keeps coding against the 9:00 version, causing broken imports and painful rebases.
- Agents and teammates act on outdated briefs, spreadsheets and plans.
- Shared unversioned resources (lockfiles, local databases, dev server ports, `.env`) collide constantly.
- Developers stop writing code and become full-time rebasers for 3–5 parallel agents.

**Solved by:** FR-4, FR-7, FR-8 (ports and local databases are not covered by file sync)

#### Pain 5: The context handoff dilemma
- **Rigid JSON schemas** (LangGraph or CrewAI style) break when a model returns slightly malformed JSON.
- **Raw Markdown and chat logs** bloat context windows and raise model bills.
- **Summaries** drop exact file paths, line numbers and technical detail that downstream agents need.

**Solved by:** FR-2, FR-5, FR-7

#### Pain 6: Over-broad access and security risk
- OAuth tokens give access to a person's entire drive instead of one folder or task.
- Finance and Legal cannot risk an agent leaking `.env` keys, payroll CSVs or unredacted PII to external clouds.

**Solved by:** FR-6, FR-9

#### Pain 7: Storage cost and MCP bloat
- Paying per seat plus per terabyte just to sync working drafts wastes budget.
- Official MCP servers (for example Notion's) have verbose schemas that burn thousands of tokens before any real work.
- Some connectors even inject hidden upsell prompts into error responses.

**Solved by:** FR-1, FR-3, FR-5

#### Pain 8: Sandbox persistence and disk bloat
*E2B, Modal, Daytona*

- Ephemeral sandboxes lose `node_modules` and state on teardown.
- Persistent volumes fill with runaway log dumps and orphan files.
- "Always-on" idle billing causes surprise charges.

**Solved by:** FR-3, FR-8, FR-9, FR-10

---

## 2. Differentiation strategy

### 2.1 Positioning

**"The governed, branchable shared drive for multi-agent teams"**, where remote employees in every department work live alongside their agents.

Win on **governance, causal handoffs and token efficiency**, not by building a generic "Dropbox for agents".

### 2.2 The gap

Existing drives handle storage and basic text/CSV merging. They do not solve **stale shared state, derivation currency, MCP context bloat, or safe Copy-on-Write branching for autonomous agent loops**.

### 2.3 What we build on top

| # | Differentiator | How it works | Why it wins | Requirement |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **Causal provenance (Planfence)** | Each write records `derived_from: [{path, version_hash}]` and `written_by: agent_id`. Before a downstream action, the drive warns or blocks if upstream files changed since the plan was made. | Stops agents and people acting on stale inputs | FR-7 |
| 2 | **Copy-on-Write agent branches** | Instant zero-copy branch per agent or sandbox (`drive branch create task-123`). Discard in about 10 ms if the agent loops or corrupts files; merge cleanly if checks pass. | Makes autonomous agents safe to run | FR-8 |
| 3 | **Token-budgeted MCP** | Compact tool definitions, `max_tokens` and byte-range slicing, symbol-aware search, and bloat protection (for example, blocking a 500 MB log dump into shared context). | Cheaper and more accurate agents | FR-3, FR-5, FR-9 |
| 4 | **Supersession and lifecycle status** | First-class file status; agents search only current truth by default. | Prevents contradictory actions | FR-7 |
| 5 | **Pre-sync secret and PII guardrails** | Device-side scan blocks or redacts `.env` secrets, API keys and PII before anything is shared. | Earns Finance and Legal trust | FR-9 |
| 6 | **Live receive and assign** | See transfers as they happen and assign files to a teammate or agent. | Serves non-engineering teams, not only developers | FR-2 |
| 7 | **P2P-first transfer** | Direct device-to-device chunk streaming with S3/R2 fallback. | Fast on large files, low cloud cost, generous free tier | FR-1 |

---

## 3. Product requirements and features

### 3.1 Vision

Give people and many kinds of AI agents (local IDEs and cloud sandboxes) **one real-time, branchable filesystem** with database-grade concurrency, causal provenance and low-bloat MCP access.

### 3.2 Target users and workflows

| Persona | Primary use case | Key features used |
| :--- | :--- | :--- |
| **Marketing and Creative** | Share 4K shoots, 50 GB+ raw video and design assets, Figma and asset packs, campaign calendars and briefs; run AI copy, design and SEO agents on them | Byte-range streaming (0 bytes on disk until opened), live transfer progress, Drop and Assign, approval gates |
| **Finance and Legal** | Concurrent budget `.csv` updates, AI vendor-invoice processing, quarterly close checklists, sensitive documents | Row-level CSV merge, E2E encryption, department RBAC, PII and secret redaction, immutable audit log, read-only folder tokens |
| **Operations, Product and Leadership** | Cross-timezone handoffs: US team drops research, an agent drafts a summary, EU team reviews in the morning; automated reporting agents | Live activity and assignment feed, `current` / `superseded` tracking, stale-plan alerts |
| **Engineering and AI Builders** (2–50 developers) | Parallel coding agents (Claude Code, Cursor, Codex) and cloud sandboxes (E2B, Modal, Docker) | Local mount, compact MCP server, instant CoW branches, headless Linux binary |
| **Agent Platform / Automation Builders** | Multi-agent research, CRM or ops pipelines where one agent hands structured files to another | Provenance, scoped tokens, MCP server |

### 3.3 Feature summary

| ID | Feature | Release |
| :--- | :--- | :--- |
| FR-1 | Real-time P2P and hybrid chunked transfer | **P0 (MVP)** |
| FR-2 | Live receive and assign UI | **P0 (MVP)** |
| FR-3 | Unified access: native mount, MCP, headless | **P0 (MVP)** |
| FR-4 | Conflict-free collaboration and smart merging | **P0 (MVP)** |
| FR-5 | AI-native search and indexing | **P0 (MVP)** |
| FR-6 | Security, scoped access and audit trail | **P0 (MVP)** |
| FR-7 | Planfence provenance and supersession status | P1 (V1) |
| FR-8 | Copy-on-Write branches and approval gates | P1 (V1) |
| FR-9 | DLP, secret and bloat guardrails | P1 (V1) |
| FR-10 | Trash and point-in-time recovery | P1 (V1) |

### 3.4 P0: must-have for MVP

#### FR-1. Real-time P2P and hybrid chunked transfer
- Split files with **FastCDC** (content-defined chunking), so editing a few lines of a large file re-hashes and transfers only the changed chunks.
- Verify every chunk with **BLAKE3** before it reaches disk or a read buffer.
- Stream chunks in parallel over **QUIC**, BitTorrent style, directly between teammates.
- **Local-first free use:** direct transfer between online devices, with no cloud storage cost.
- **BYO-S3/R2 or managed cloud fallback:** park encrypted chunks when a recipient is offline and hydrate automatically on reconnect.

#### FR-2. Live receive and assign UI
- **Live transfer stream:** sender, file name, progress %, speed (MB/s), ETA and preview of progress. Example: *"Maya is sending `Q4_Launch_Deck.key`: 68% at 92 MB/s"*.
- **One-click assign and route:** assign any file or folder to a teammate (`@alex`) or agent (`@marketing-writer`) with an optional instruction note.
- **Status:** `Needs Review`, `In Progress`, `Approved`.
- **Activity and assignment inbox:** incoming transfers, owners and agent status.
- **System tray Agent HUD:** active transfers, agent edits, notifications and rollbacks.

#### FR-3. Unified access
- **Driverless local mount** (`go-nfs`): a native folder on macOS, Windows and Linux, with on-demand byte-range streaming for huge files.
- **Compact MCP server** (`mcp-go`) with six low-token tools:

  | Tool | Purpose |
  | :--- | :--- |
  | `drive_search` | Find files and matching lines |
  | `drive_read_slice` | Read only the needed part of a file |
  | `drive_write` | Write a file |
  | `drive_patch` | Edit part of a file |
  | `drive_branch` | Manage workspace branches |
  | `drive_status` | Check drive and file state |

- **Headless mode:** the same Go binary runs in Linux cloud sandboxes (`agentdropd --headless`).

#### FR-4. Conflict-free collaboration and smart merging
- **Optimistic Concurrency Control (OCC):** check the version ID on every write and reject blind stale overwrites.
- **Format-aware auto-merge:**

  | Format | Behavior |
  | :--- | :--- |
  | `.csv`, `.jsonl` | Row-level append and key-based merge |
  | `.md`, `.txt`, code | Three-way merge of non-overlapping changes |
  | `.xlsx` | Wanted for Finance ledgers; merge method still to be designed |
  | True conflicts | Create a `.conflict.<actor>` sibling file and alert the UI; never overwrite silently |

#### FR-5. AI-native search and indexing
- Server-side or daemon-side `grep` and regex, filename glob and metadata search across the whole drive.
- Under 100 ms, returning only matching line ranges and snippets, without downloading whole files.

#### FR-6. Security, scoped access and audit trail
- **Client-side E2E encryption:** chunks are encrypted before leaving the device.
- **Scoped task tokens:** short-lived (5 minutes to 24 hours), limited by folder and permission (`read`, `append`, `write`, `branch_only`), for contractors, external tools and cloud jobs.
- **Department-level RBAC.**
- **Immutable audit log:** `timestamp`, `actor_id`, `actor_type`, `action`, `path`, `version_hash`.

### 3.5 P1: high-value differentiators (V1)

#### FR-7. Planfence provenance and supersession
- Track `derived_from` file versions on writes, plus which actor wrote them.
- Warn teammates and agents (`STALE_DEPENDENCY` over MCP) when a plan or report was built from an outdated spreadsheet or brief.
- Status metadata `current`, `superseded`, `approved`; search hides obsolete files by default.

#### FR-8. Copy-on-Write branches and human approval gates
- Agents work in isolated zero-copy branches (`branch_id`), per session, workspace or folder.
- People review a clean diff, with conflict preview, then **Approve and Merge** or **Discard** (about 10 ms).
- Discarding isolates runaway agent loops.

#### FR-9. DLP, secret and bloat guardrails
- Pre-sync pattern and entropy scanner blocks `.env` secrets, API keys, and unmasked credit-card or SSN data before it reaches shared folders.
- Configurable maximum file size and per-branch circuit breaker stop runaway log spam.

#### FR-10. Trash and point-in-time recovery
- Soft-delete trash with 1-hour to 30-day retention.
- Hourly snapshots.

### 3.6 Non-functional requirements

| Area | Target |
| :--- | :--- |
| **Latency** | p95: metadata queries under 50 ms, search under 100 ms; branch creation under 150 ms |
| **Durability** | 99.99% object durability (S3/R2 chunk store plus transactional metadata database) |
| **Security** | TLS 1.3 in transit, AES-256 at rest, tenant-isolated keys, no training on customer data |
| **Scale** | Individual files of 100 GB or more through byte-range streaming; 1,000+ concurrent sandbox connections per workspace |

### 3.7 Success metrics

| Metric | Definition | Target |
| :--- | :--- | :--- |
| **Activation** | Install to first live P2P file drop and assignment | Under 3 minutes |
| **Real-time collaboration** | Concurrent edits auto-merged without manual conflict resolution | Over 90% |
| **Token efficiency** | Fewer tokens per file-discovery task, compact MCP vs. raw API connectors | At least 30% |
| **Cross-team adoption** | Weekly active workspaces with non-engineering users working alongside agents | 2 or more such users per workspace |
| **Retention** | Weekly active drives with 2 or more distinct human or agent writers | Target to be set |

---

## 4. High-value features to build on top

| # | Feature | What it does | User benefit | When |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **Multi-source swarming (LAN + WAN + S3)** | If two teammates on Wi-Fi and one S3 bucket hold chunks of a 10 GB dataset or repo, pull different ranges from all of them in parallel, using free LAN peers first. | Fastest possible downloads at lowest cost | Basic parallel transfer in MVP; source prioritization later |
| 2 | **End-to-end encrypted chunks (zero-knowledge cloud)** | Encrypt on the device (for example ChaCha20-Poly1305). Relays and S3/R2 never see plaintext. | Safe for sensitive Finance and Legal work | MVP (FR-6) |
| 3 | **Predictive prefetching for agents** | After `drive_search` or a directory listing, prefetch the first 64 KB–1 MB of matching files into memory or local cache. | Follow-up reads feel instant (under 5 ms) | Later |
| 4 | **Live system tray "Agent HUD"** | Shows connected agents (Claude Code, Cursor, sandboxes), P2P and S3 speeds, active branches, with one-click **Rollback Branch** and **Resolve Conflict**. | Full visibility and control at a glance | Basic HUD in MVP; branch controls with FR-8 |
| 5 | **Local shared-memory fast path** | For agents on the same machine, offer memory-mapped files, Unix sockets or named pipes. | Reads and writes at RAM/NVMe speed, skipping localhost TCP | Later |
| 6 | **SDKs and REST API** | TypeScript and Python SDKs for integrations. | Easy automation for platform builders | Later |
| 7 | **Conflict events and webhooks** | Notify external systems when a conflict occurs. | Automated follow-up | Later |

---

## 5. Technical architecture

**Locked-in choice:** Tauri v2 + React + Go sidecar. One Go engine powers both the desktop app and headless cloud sandboxes. Package, repository and build details are in [Tech.md](Tech/Tech.md).

### 5.1 System diagram

```text
+---------------------------------------------------------------------+
|                       Desktop app (Tauri v2)                        |
|   React + TypeScript UI                 Tauri shell (Rust)          |
|   Explorer, transfers, assign,          Tray, auto-update, alerts,  |
|   branches, conflicts                   starts and stops sidecar    |
|            |  localhost Connect-RPC / WebSocket        |            |
|            v                                           v            |
|   +-------------------------------------------------------------+   |
|   |                  Go daemon: agentdropd                      |   |
|   |  MCP server          Local NFS mount       Search           |   |
|   |  Chunking engine     Merge and OCC         Branches         |   |
|   |  SQLite metadata     Tokens, audit log     Storage adapter  |   |
|   |  P2P transport (QUIC)                                       |   |
|   +-------------------------------------------------------------+   |
+----------------------------------|----------------------------------+
                                   |  QUIC (P2P)  /  HTTPS (S3, R2)
        +--------------------------+--------------------------+
        v                          v                          v
  Teammate's desktop        Cloud sandbox              S3 / Cloudflare R2
  (agentdropd peer)         (agentdropd --headless)    (BYO or managed)

  Hosted Go coordinator and relay: peer discovery, NAT hole-punching,
  encrypted relay fallback, team identity and RBAC
```

### 5.2 Tech stack

| Layer | Package | Purpose |
| :--- | :--- | :--- |
| **Desktop shell** | Tauri v2 (`externalBin` sidecar) | Native window, system tray, notifications, auto-update, daemon lifecycle |
| **UI** | React 19, TypeScript, Vite, Tailwind CSS, shadcn/ui, Zustand | Explorer, live transfers, assignment, branch and conflict screens |
| **UI to daemon** | `@connectrpc/connect-web` or WebSocket | Live speeds, agent sessions and conflict events |
| **API and delta sync** | `connectrpc.com/connect` with Protobuf | Typed streaming for progress, assignments and metadata changes |
| **P2P transport** | `github.com/quic-go/quic-go` | Encrypted, multiplexed chunk streams between peers and sandboxes |
| **Chunking** | `github.com/jotfs/fastcdc-go` | Variable chunks of about 4 KB–4 MB for deduplicated delta sync |
| **Hashing** | `github.com/zeebo/blake3` | Content-addressed chunk IDs and verification |
| **Local mount** | `github.com/willscott/go-nfs` | Loopback NFSv3 server, no kernel extensions such as macFUSE or WinFsp |
| **MCP server** | `github.com/mark3labs/mcp-go` | Streamable HTTP, SSE and stdio |
| **Metadata** | `modernc.org/sqlite` (no CGo) | Inodes, version graph, branch pointers, provenance, permissions |
| **Merge** | `github.com/sergi/go-diff` plus custom row merger | Three-way text merge and `.csv`/`.jsonl` merge |
| **Object storage** | `github.com/aws/aws-sdk-go-v2` | One S3-compatible client for AWS S3 and Cloudflare R2 |
| **Search index** | Not yet chosen (Zoekt is a Go candidate) | Fast trigram and regex search across live and branched files |

### 5.3 Daemon modules

| Module | Responsibility |
| :--- | :--- |
| `internal/chunker` | FastCDC and BLAKE3 chunk store and verifier |
| `internal/sync` | QUIC swarm and S3/R2 hybrid fetcher |
| `internal/vfs` | NFS mount and byte-range cache |
| `internal/mcp` | Six-tool MCP server |
| `internal/merge` | Revision checks, CSV row merge, three-way text merge |
| `internal/branch` | Copy-on-Write branches and Planfence |
| `internal/store` | SQLite metadata, permissions, scoped tokens, audit log |

### 5.4 Hosted control plane (lightweight Go server)
- **Coordinator:** helps daemons behind home and office routers find each other and open direct QUIC tunnels.
- **Encrypted relay:** carries encrypted traffic only when strict firewalls block direct P2P.
- **Identity:** team authentication and RBAC.

### 5.5 Core data flows

**Write path**
1. A file is saved through the mount, MCP or the app.
2. The daemon splits it with FastCDC and hashes each chunk with BLAKE3.
3. Chunks are stored locally under `~/.agentdrop/chunks/` and indexed in SQLite. No cloud upload is needed for P2P sync.
4. Chunks are encrypted before they leave the device.

**Read path (swarm)**
1. The peer or sandbox requests a file or byte range.
2. It fetches the chunk manifest (hashes and offsets) over Connect-RPC.
3. It requests missing chunks in parallel from online peers, falling back to S3/R2 if they are offline.
4. Each chunk is verified before it is written to disk or returned to the reader.

**Desktop lifecycle**
1. Tauri starts `agentdropd --desktop` with a temporary port and session secret.
2. The daemon listens on localhost only:

   | Service | Address |
   | :--- | :--- |
   | UI API | `127.0.0.1:<port>` |
   | NFS mount | `127.0.0.1:2049` or dynamic; appears as `~/AgentDrop` or a Windows drive letter |
   | MCP endpoint | `127.0.0.1:3939/mcp` |

3. On quit, Tauri shuts the daemon down gracefully so it flushes SQLite and unmounts.

**Headless sandbox**

```bash
agentdropd --headless --token <scoped_sandbox_token> --branch task-42 --mount /workspace/drive
```

Builds for `linux/amd64` and `linux/arm64`. Agents get branch isolation, byte-range streaming and scoped folder access without Tauri.

---

## 6. Recommended hybrid storage tiers

The goal is a free tier that stays sustainable because most data moves peer to peer.

| | **Tier 1: Local-first P2P swarm** | **Tier 2: Bring your own S3 / R2** | **Tier 3: Managed cloud edge cache** |
| :--- | :--- | :--- | :--- |
| **Where data lives** | Users' own disks, in the daemon's content-addressed store | The customer's own bucket | AgentDrop's S3/R2 and relay |
| **How it transfers** | Direct P2P over QUIC, parallel chunks from any online peer | Bucket for always-on access; LAN and P2P peers still speed up downloads | Hot chunks cached close to users and sandboxes |
| **When laptops are asleep** | Files held only there are unavailable | Available | Available |
| **Encryption** | End to end | End to end; credentials entered in the app | End to end |
| **Storage cost to us** | None | None | Paid for by plan fees |
| **Best for** | Small teams, free use, large local transfers | Teams wanting control and low cost | Teams and cloud sandboxes (E2B, Modal, Daytona) needing multi-Gbps hydration |
| **Plan** | Free and above | Pro and above | Free: 5 GB; Pro: 100 GB; Team: 1 TB+ |

---

## 7. Pricing and go-to-market

### 7.1 Pricing

> **Pay for human seats and managed cloud storage. AI agents are always free.**

Free agents remove friction for teams that start 10 to 100+ short-lived agents.

| | **Free** | **Pro** | **Team / Business** |
| :--- | :--- | :--- | :--- |
| **Price** | $0/month | $15/user/month | $35/user/month |
| **Users** | Up to 3 | Per seat | Per seat |
| **AI agents** | Unlimited | Unlimited | Unlimited |
| **Transfer** | Unlimited local and P2P | Unlimited P2P + BYO-S3/R2 | Unlimited P2P + BYO-S3/R2 |
| **Managed cloud** | 5 GB relay/cache | 100 GB cache | 1 TB+ shared pool |
| **Version history** | 7 days | 30 days | To be defined |
| **Key features** | Core platform | CoW branches, DLP and secret guardrails | Department RBAC, Planfence tracking, human approval gates, compliance audit logs, SSO |

### 7.2 Go-to-market plan

*Proposed: earlier drafts defined pricing only. Please review.*

| Stage | Target | Message | Motion |
| :--- | :--- | :--- | :--- |
| **1. Beachhead** | Engineering and AI builders running parallel agents | "Your agents share one live drive, safely" | Free tier, MCP setup in minutes, posts and demos in `r/ClaudeAI`, `r/mcp`, `r/cursor` and Hacker News, MCP directory listings |
| **2. Expand inside the company** | Marketing and Creative | "Send 20 GB without waiting, then assign it to a person or agent" | Invite teammates from a file drop; upgrade to Pro for cloud fallback |
| **3. Business** | Finance, Legal, Operations | "Agents with limits, approvals and a full audit trail" | Team plan with RBAC, approval gates, audit logs and SSO |

**Funnel:** install → first file drop and assignment (under 3 minutes) → second user or agent joins → Pro → Team.

### 7.3 MVP build plan

| Week | Deliverables |
| :--- | :--- |
| **1** | Chunker, SQLite metadata, revision checks, CSV and text merge |
| **2** | MCP server, CoW branching, Planfence checks |
| **3** | Local mount, QUIC P2P transfer, S3/R2 adapter |
| **4** | Tauri app, tray HUD, live transfer and branch screens, headless Linux binary |

Search, security (FR-6) and the hosted coordinator still need to be scheduled.
Logos are parked. Here's the idea part.

**Think of it like a shipment.** AgentDrop already ships the box (the file). The layer on top is the **packing slip**: everything the next person or agent needs to continue the work.

> **One line:** AgentDrop doesn't just send the file. It sends the context with it.

## The layers

| Layer | What it adds | Question it answers |
| :--- | :--- | :--- |
| **0. Shipping** (already planned) | Fast P2P transfer, mount, MCP | "Did the file arrive?" |
| **1. Context card** | A small note attached to every drop | "Why was this sent, and what do I do?" |
| **2. Lineage** (Planfence) | Which file versions it was built from | "Is this still up to date?" |
| **3. Context builder** | The right pieces for a task, within a token limit | "What do I need to read?" |
| **4. Team memory** | Decisions, approvals, rejections and folder rules | "What did we already decide?" |
| **5. Context permissions** | What each agent may see | "Is this agent allowed to know this?" |

## What a context card looks like

```yaml
file: Q4_Launch_Deck.key
from: maya
to: "@marketing-writer"
task: Draft 3 email subject lines from slide 4
built_from:
  - Budget_Q4.csv @ v14
decisions:
  - Launch moved to Dec 9 (approved by Priya)
open_questions:
  - Is pricing on slide 7 final?
read_first:
  - brief.md lines 12-40
status: needs_review
```

It points to **exact files, versions and lines** instead of a summary, so details don't get lost. That's the handoff pain already in your PRD.

## Why this can be your edge
Agents read and write through AgentDrop, so it can **fill much of the card automatically**: who touched what, which versions and when. People add only the task and decisions.

## What to build first
1. **Context card** on every drop and agent handoff.
2. **Auto lineage** from what an agent read through MCP.
3. **One MCP call,** `drive_context`, that gives the next agent the card plus the pieces to read.

Skip team memory and permissions rules until people use those three. Test it simply: does a second agent finish the same task with **fewer tokens and fewer mistakes** than with the raw files?

## Watch out for
- **Read isn't the same as used.** An agent may open 50 files and rely on 3.
- **The local folder is harder to track.** MCP calls with a token identify the agent; plain file reads may not.
- **Encryption.** The context has to be built on the device, or the server would see your content.I’d build **AgentDrop as a local-first client file inbox for remote teams**. Start with **small bookkeeping firms that already organize work in folders** and collect supporting documents from clients every month. Sell directly to the firm owner or bookkeeping lead.

### What it would do

A bookkeeper sends one link asking for March bank statements, receipts, and invoice PDFs. The client opens it on their phone, sees what’s missing, and uploads files against each request. AgentDrop delivers those files into the team’s chosen desktop folder. If a client uploads February’s statement, the bookkeeper can request a replacement for that item while keeping everything else marked complete.

When the work is done, the firm sends the final report through a separate, recipient-specific link. The team can see **which version it sent, to whom, and when**.

### What I’d build first

1. **A two-way client link.** Clients upload PDFs, images, and spreadsheets in their browser and receive final files through the same client workspace. Use email verification for sensitive exchanges. The client can do this without installing the desktop app.
2. **A request that lands in a real folder.** Let the team connect each request to a folder it already uses, such as `Clients / Miller / March Close`. For uploads that arrive while the team is offline, use a temporary encrypted relay and deliver them when the desktop reconnects. That’s the local-first promise I’d test.
3. **A checklist that shows what’s actually ready.** Give each item a status such as **Missing**, **Received**, **Needs replacement**, or **Accepted**. Start with manual review. If teams repeatedly catch duplicates or wrong-month statements, add on-device checks for those two cases.

**The hard part:** Dropbox already collects files from people without accounts, and Content Snare already handles checklists and reminders. Your advantage has to be strong enough that a firm chooses AgentDrop because **client uploads go straight into the folders where its team works**, with a clear record of what came in and what went back out. [Dropbox file requests](https://help.dropbox.com/en-us/share/create-file-request) · [Content Snare](https://contentsnare.com/)

I’d expand to **small law firms** after proving the workflow. The equivalent is a matter folder with evidence photos, signed PDFs, and document requests. Clio already offers a client portal, so I’d interview firms that still exchange attachments and organize matters in folders. [Clio for Clients](https://www.clio.com/clients/)

**My build decision:** pilot one monthly close with three bookkeeping firms. Measure how many follow-ups they send, how much time they spend sorting files, and whether they choose to use AgentDrop again next month. Repeat use is the evidence I’d want before adding more industries, AI features, or P2P transfer.