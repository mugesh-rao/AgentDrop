# AgentDrop Docs: Implementation Plan

> A Notion-style place inside AgentDrop where remote teams and their agents write ideas together.
> Paste markdown, see it rendered, edit it, and have changes appear live for others, including after working offline.
>
> **Status:** the screen is built with demo sync (see [§2](#2-what-exists-today)). The real editor and sync engine are planned below.
> **Related:** [Design.md](../brand/Design.md) · [PRD](../agent_drive_prd.md) · [Tech.md](Tech.md) · Library data checked 2026-11-28.
>
> **Backend update:** [Backend-Plan.md §12](Backend-Plan.md#12-docs) drops `y-indexeddb`. The daemon on the same machine stores every update, so the webview doesn't need its own offline copy. Where this file mentions `y-indexeddb`, read "the local daemon". The Go side uses `reearth/ygo`.

---

## Contents

1. [Goals](#1-goals)
2. [What exists today](#2-what-exists-today)
3. [Editor library decision](#3-editor-library-decision)
4. [Architecture](#4-architecture)
5. [Data model](#5-data-model)
6. [Docs are also files](#6-docs-are-also-files)
7. [Sync: online, offline and back](#7-sync-online-offline-and-back)
8. [Security, permissions and agents](#8-security-permissions-and-agents)
9. [Performance targets](#9-performance-targets)
10. [Screen design](#10-screen-design)
11. [Phases and tasks](#11-phases-and-tasks)
12. [Testing](#12-testing)
13. [Risks and open questions](#13-risks-and-open-questions)

---

## 1. Goals

| Goal | Done when |
| :--- | :--- |
| Capture ideas fast | A new doc takes one click; pasted markdown renders at once |
| Notion-like editing | Type in the rendered page; `/` inserts blocks; markdown shortcuts work |
| Live collaboration | Another person sees a keystroke in under 300 ms on a normal connection, with cursors |
| Offline first | Every edit works offline and merges without lost text when back online |
| Works for agents | Agents read and write docs as `.md` through MCP, on branches when required |
| Private | Content is end-to-end encrypted between members |

**Not in v1:** databases/kanban inside docs, public web publishing, comments with threads, real-time editing of `.docx`.

---

## 2. What exists today

Built in `apps/desktop` (UI only, no backend):

| Piece | File | Note |
| :--- | :--- | :--- |
| Docs screen | `pages/DocsPage.tsx` | Page list, editor, details panel |
| Markdown renderer | `components/docs/Markdown.tsx` | Small in-house renderer, never injects raw HTML |
| Click-to-edit blocks | `components/docs/BlockEditor.tsx` | Edits one block's markdown at a time |
| Paste / import | `components/docs/PasteMarkdownModal.tsx` | Paste or drop a `.md` file, live preview |
| Demo sync | `lib/docsSync.ts` | `localStorage` + `BroadcastChannel`: live between two tabs on one machine |

**Limits of the demo sync** (all removed in phases 1–3):
- It works only between tabs of the same browser, not between people.
- It syncs whole documents. If two sides edit the same doc while one is offline, it keeps both by creating a conflict copy instead of merging.
- No cursors, no encryption, no server.

The renderer and block editor are placeholders for the Tiptap editor. The screen layout, store actions and sync status UI are meant to stay.

---

## 3. Editor library decision

| Option | Version | Licence | Last publish | Fit |
| :--- | :--- | :--- | :--- | :--- |
| **Tiptap 3** (`@tiptap/react`, `@tiptap/markdown`) | 3.35.1 | MIT | Nov 2026 | **Chosen.** Headless, so it follows our design tokens; official Yjs collaboration |
| BlockNote (`@blocknote/*`) | 0.57.0 | MPL-2.0; AI/XL packages GPL-3.0 or paid | Oct 2026 | Fastest Notion look, but brings its own styling and block format; markdown export is lossy |
| Milkdown (`@milkdown/kit`) | 7.23.0 | MIT | Oct 2026 | Markdown-first and a good fallback; smaller ecosystem for Notion-style UI |
| `novel` | 1.0.2 | Apache-2.0 | Jan 2025 | Built on Tiptap 2; little recent activity. Good to borrow ideas |
| `@patikadev/novel` (linked) | 0.1.49 | Apache-2.0 | Feb 2025 | Fork that expects React 18, Next.js and Vercel/OpenAI services. **Not suitable** |
| `react-notion-wysiwyg` (linked) | 0.1.16 | MIT | Aug 2024 | Peer dependency is React 18 only; we use React 19. **Not suitable** |
| `habdullahjaved/notion-text-editor` (linked) | — | **No licence** | Mar 2026 | Good reference for the stack (Tiptap 3, React 19, Tailwind 4), but **we may not copy its code** |

**Sync library:** `yjs` 13.6.33 (MIT), a CRDT: every side can edit offline and all copies converge. With `y-indexeddb` for local storage and `y-protocols` for cursors.

### Packages to add in phase 1
```bash
pnpm add @tiptap/react @tiptap/starter-kit @tiptap/markdown @tiptap/extension-collaboration @tiptap/extension-collaboration-caret @tiptap/extension-list @tiptap/extension-table @tiptap/suggestion @tiptap/y-tiptap yjs y-indexeddb y-protocols
```
Check each extension name against the Tiptap 3 docs when installing; some were merged or renamed in v3.

---

## 4. Architecture

```text
┌──────────────── Desktop app (Tauri webview) ────────────────┐
│  Docs screen (React)                                        │
│    Tiptap editor  ⇄  Y.Doc  ⇄  y-indexeddb (offline copy)   │
│                        ⇅                                    │
│                 DocProvider (our WebSocket client)          │
└────────────────────────┼────────────────────────────────────┘
                         │ ws://127.0.0.1:<port>/docs  (session token)
┌────────────────────────▼─────────────── agentdropd (Go) ────┐
│  internal/docs                                              │
│   • append-only update log + snapshots (SQLite)             │
│   • markdown projection  →  <folder>/<title>.md             │
│   • MCP: drive_read_slice / drive_patch work on docs        │
│   • encrypt → send to peers                                 │
└───────────┬───────────────────────────────┬─────────────────┘
            │ QUIC (direct, same chunks)    │ WebSocket (fallback)
     Teammate's daemon              Hosted coordinator/relay
                                    stores encrypted updates for
                                    members who are offline
```

**Rules**
1. The webview only talks to the local daemon. It never talks to the internet.
2. A doc's live state is a **Y.Doc**. Updates are small binary deltas.
3. The relay cannot read content: it stores and forwards encrypted bytes with sequence numbers.
4. Headless sandboxes use the same daemon, with no webview.

### Go side
Pure-Go Yjs ports exist, for example [reearth/ygo](https://pkg.go.dev/github.com/reearth/ygo) and [Deln0r/ygo](https://github.com/Deln0r/ygo). Both describe themselves as compatible with Yjs 13; **we have not verified this**. A pure-Go port keeps `CGO_ENABLED=0`.

**Spike first (3 days):** replay 10,000 random edits from the JavaScript editor into the Go library, and back. Compare the resulting text byte for byte.
**If it fails:** the daemon treats updates as opaque bytes (store and forward only), and the desktop app writes the `.md` projection. Headless agents then edit the `.md` file and a desktop client merges it.

---

## 5. Data model

```sql
CREATE TABLE docs (
  id           TEXT PRIMARY KEY,      -- uuid
  folder_id    TEXT NOT NULL,
  title        TEXT NOT NULL,
  md_path      TEXT NOT NULL,         -- projection in the shared folder
  md_hash      TEXT,                  -- BLAKE3 of the last projection we wrote
  status       TEXT NOT NULL DEFAULT 'current',  -- current | superseded | approved
  created_by   TEXT NOT NULL,
  updated_at   INTEGER NOT NULL
);

CREATE TABLE doc_updates (
  doc_id     TEXT NOT NULL,
  seq        INTEGER NOT NULL,        -- local order
  actor_id   TEXT NOT NULL,           -- person or agent
  update_enc BLOB NOT NULL,           -- encrypted Yjs update
  synced     INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (doc_id, seq)
);

CREATE TABLE doc_snapshots (          -- compaction and version history
  doc_id     TEXT NOT NULL,
  version    INTEGER NOT NULL,
  state_enc  BLOB NOT NULL,
  upto_seq   INTEGER NOT NULL,
  label      TEXT,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (doc_id, version)
);
```

TypeScript (already in `types/workspace.ts` as `DocItem`) keeps `content` as markdown for the demo. In phase 1, `content` becomes the Y.Doc, and `DocItem` keeps only metadata.

---

## 6. Docs are also files

Every doc appears as a normal `.md` file in its shared folder, so agents, editors and search can use it.

| Direction | How |
| :--- | :--- |
| Editor → file | Debounced 1 s after the last change: serialize to markdown, write the file, store its hash |
| File → editor | The daemon notices a change whose hash differs from the one it wrote. It computes a text diff against the last projection and applies it as a Yjs transaction signed by that actor |
| Agent through MCP | Same as above. With "Agents work on branches" on, the change goes to a branch and appears as a **suggestion to approve** |

**Supported markdown (round-trips safely):** headings, paragraphs, bold/italic/strike/code, links, images, bullet, numbered and task lists, quotes, fenced code, tables, dividers.
**Anything else** (raw HTML, footnotes, front matter) is kept as a raw block and written back unchanged. Round-trip tests protect this.

---

## 7. Sync: online, offline and back

### Message types (webview ⇄ daemon ⇄ peers)
| Message | Content | Purpose |
| :--- | :--- | :--- |
| `hello` | doc id, state vector or last `seq` | "This is what I have" |
| `update` | encrypted Yjs update | A change |
| `ack` | doc id, `seq` | "Saved" (clears the pending count) |
| `presence` | cursor, name, human or agent | Live cursors; never stored |
| `snapshot` | encrypted state | Compaction |

### Offline → online
1. While offline, edits go to `y-indexeddb` and the daemon's update log with `synced = 0`.
2. The screen shows **Offline · N changes waiting**.
3. On reconnect, each side sends `hello`. Local daemons compare Yjs state vectors; the relay compares sequence numbers because it cannot read content.
4. Missing updates are exchanged and applied. Yjs merges text automatically.
5. Pending rows become `synced = 1`; the screen shows **Synced**.

### When merging is not enough
A clean merge can still be wrong in meaning (two people rewrite the same paragraph). After a reconnect that changed a block both sides edited:
- highlight those blocks and show "Edited by Alex while you were offline",
- keep both snapshots in history with one-click restore.

### Compaction
When a doc passes 500 updates or 1 MB of log, a member's client writes an encrypted snapshot. Updates older than the snapshot are deleted after all members have acknowledged it, or after 30 days.

---

## 8. Security, permissions and agents

| Topic | Rule |
| :--- | :--- |
| Local socket | Bound to `127.0.0.1`, requires the session token, checks the `Origin` header |
| Encryption | Updates, snapshots and images are encrypted with the folder key before leaving the device |
| Roles | Owner and Can edit write; Read only receives updates but cannot send them (enforced by daemons, by signature) |
| Agents | Scoped token: `read`, `append`, `write`, `branch_only`. Agents show as presence with the robot avatar |
| Secret scanner | Runs on new text before it syncs; a hit blocks that update and tells the author |
| Rendering | No raw HTML execution. Links allow only `http`, `https` and `mailto` |
| Images | Stored as chunks in the drive, referenced by relative path |
| Audit | Log doc create, delete, share, and agent writes (one entry per editing session, not per keystroke) |

---

## 9. Performance targets

| Measure | Target |
| :--- | :--- |
| Open a 2,000-line doc | Under 500 ms |
| Paste 200 KB of markdown | Rendered under 1 s, UI never frozen more than 100 ms |
| Keystroke to own screen | Under 16 ms |
| Keystroke to a peer | Under 300 ms (direct), under 800 ms (relay) |
| Editor code | Lazy-loaded; not part of the first screen's bundle |

---

## 10. Screen design

Follows [Design.md](../brand/Design.md): list + document + details.

```text
┌ Docs list (248px) ┬ Document ───────────────────────────┬ Details (300px) ┐
│ + New doc         │ Marketing / Q4 launch ideas         │ Sync            │
│ Search            │ [avatars]  ● Synced   [Page|Markdown]│ Here now        │
│ Marketing         │                                     │ On this page    │
│  • Q4 launch ideas│  # Rendered markdown                │ History         │
│ Operations        │  Click any block to edit            │ File path       │
│  • Ideas inbox    │  + Add block                        │ Assign / Export │
└───────────────────┴─────────────────────────────────────┴─────────────────┘
```

| State | What the user sees |
| :--- | :--- |
| Synced | Green dot, "Synced" |
| Saving | Blue live dot, "Saving…" |
| Offline | Amber badge "Offline · 3 changes waiting" + "Go online" |
| Both sides edited | Conflict copy (demo) → highlighted blocks (phase 2) |
| Someone else here | Avatar with live dot; cursor with name (phase 2) |
| Agent suggestion | Branch banner with "Review diff" and "Approve & merge" (phase 4) |

---

## 11. Phases and tasks

Estimates are rough, for one experienced developer.

### Phase 0: Screen and demo (done)
- [x] Docs route, nav item, page list, details panel
- [x] Paste and import markdown with preview
- [x] Click-to-edit blocks and raw markdown mode
- [x] Offline switch, pending changes, reconnect with conflict copy

### Phase 1: Real editor, solo and offline (1.5 weeks)
- [ ] Install Tiptap 3, Yjs, y-indexeddb
- [ ] `components/docs/Editor.tsx`: Tiptap + design-token styles; lazy-loaded
- [ ] Slash menu (`/heading`, `/todo`, `/table`, `/code`), markdown shortcuts, paste markdown
- [ ] Replace `content: string` with a Y.Doc per doc; migrate demo docs
- [ ] Markdown import/export with round-trip tests
- **Accept:** edits survive reload offline; 50 sample markdown files round-trip without loss

### Phase 2: Live sync between devices (2 weeks)
- [ ] Spike: Go Yjs compatibility (§4)
- [ ] `internal/docs`: SQLite log, snapshots, localhost WebSocket
- [ ] `DocProvider` in the webview with reconnect and backoff
- [ ] Presence: avatars and cursors for people and agents
- **Accept:** two machines edit one doc live; 30 minutes offline on both, then merge with no lost text

### Phase 3: Peers, relay and encryption (2 weeks)
- [ ] Folder keys and update encryption
- [ ] Send updates over the existing QUIC peer connections
- [ ] Relay store-and-forward with sequence numbers and retention
- [ ] Compaction
- **Accept:** the relay database contains no readable text; a member offline for a day catches up

### Phase 4: Agents and files (1.5 weeks)
- [ ] `.md` projection and external-edit ingestion
- [ ] MCP read/search/patch on docs
- [ ] Agent branches shown as suggestions; approve or discard
- [ ] Secret scanner and audit entries
- **Accept:** Claude Code edits a doc's `.md`; the person sees it as a suggestion and approves it

---

## 12. Testing

| Level | What |
| :--- | :--- |
| Unit | Markdown round-trip; update log; compaction |
| Property | Random edits on 3 replicas, random order and delays: all must converge |
| Cross-language | JavaScript ⇄ Go update fixtures |
| End to end | Two app instances: live typing, offline, reconnect, kill the daemon mid-sync |
| Security | Bad token, wrong origin, read-only member sending updates, secret in a paste |

---

## 13. Risks and open questions

| Risk or question | Plan |
| :--- | :--- |
| Go Yjs library is not fully compatible | Spike before building; fallback in §4 |
| Markdown ⇄ editor loses formatting | Limit the supported set; keep unknown content raw; tests |
| External file edits collide with live typing | Apply as diffs; if a diff cannot apply cleanly, keep a `.conflict.<actor>.md` copy |
| Large docs get slow | Compaction; split very large docs; measure against §9 |
| Revoking a member | New folder key for future updates; they keep what they already received |
| Do docs belong to a folder, or a separate space? | **Proposed:** folder, so permissions and tokens already work |
| Comments and mentions | After v1; reuse Assignments for "please look at this" |
| Which plan includes Docs? | Decide with pricing; suggested: all plans, history length per plan |
