# AgentDrop Design System

> **Read this before you build or change any screen** in `apps/desktop`. You can be a person or an AI agent.
> It explains how the app looks, which parts already exist, and how to add a page that matches the rest.
> If this guide and the code disagree, the code in `src/components/ui` and `src/index.css` is the truth. Update this file in the same change.

**Planning the real Docs editor and sync?** Read [Docs-Plan.md](../Tech/Docs-Plan.md).

**Product in one line:** AgentDrop is a live shared drive where remote teams and their AI agents work in the same encrypted folders. Files stream peer-to-peer, and each one can be assigned to a person or an agent. See [agent_drive_prd.md](../agent_drive_prd.md).

---

## Contents

1. [Design principles](#1-design-principles)
2. [Where things live](#2-where-things-live)
3. [Design tokens](#3-design-tokens)
4. [App layout](#4-app-layout)
5. [Page patterns](#5-page-patterns)
6. [Component catalog](#6-component-catalog)
7. [Status language](#7-status-language)
8. [Interaction rules](#8-interaction-rules)
9. [Writing style](#9-writing-style)
10. [State and data](#10-state-and-data)
11. [Recipes](#11-recipes)
12. [Do and don't](#12-do-and-dont)
13. [Checklist before you finish](#13-checklist-before-you-finish)
14. [Visual references](#14-visual-references)

---

## 1. Design principles

| Principle | What it means in practice |
| :--- | :--- |
| **Calm and warm** | Warm off-white surfaces, soft cards, lots of space. No heavy shadows, gradients inside the UI, neon or glass effects. |
| **Anyone can understand it** | Our users work in Marketing, Finance, Legal, Ops and Engineering. Use plain words and add one line under each title that explains the screen. Every technical idea gets a human sentence. |
| **People and agents side by side** | Agents appear everywhere people do: lists, avatars, assignments. They always look different: **a round avatar is a person, a rounded-square robot icon is an agent.** |
| **Show it live** | Transfers, agents and branches change in real time. Use live dots, progress bars and percentages instead of making people refresh. |
| **Safe by default** | Risky actions (merge, discard, delete, disconnect) are easy to spot, never the default, and always explained. Warnings say what happened and what to do. |
| **One accent, used sparingly** | Cobalt blue (from the logo) is for data, progress and brand. Primary buttons are **black**. Status colours come only from [Status language](#7-status-language). |

Every page should answer three questions within a second: **What is this? What needs me? What can I do?**

---

## 2. Where things live

```text
apps/desktop/
├── index.html                    Fonts (Inter, Newsreader), favicon
├── public/favicon.svg            Logo: the sliced drop
└── src/
    ├── index.css                 ALL design tokens (@theme) + .eyebrow, animations
    ├── App.tsx                   Routes + global modals + Toaster
    ├── lib/
    │   ├── cn.ts                 className joiner
    │   ├── tokens.ts             Status → colour maps (use these, never hand-pick)
    │   ├── markdown.ts           Block splitting, headings, task toggle (Docs)
    │   └── docsSync.ts           Demo sync between tabs (replaced by the daemon later)
    ├── types/workspace.ts        All data types
    ├── data/mockData.ts          Demo data (replace with real API later)
    ├── data/mockDocs.ts          Demo pages for Docs
    ├── store/useWorkspaceStore.ts  Zustand store: data, UI state, actions, toasts
    ├── store/useDocsStore.ts     Docs pages, online/offline, pending edits
    ├── components/
    │   ├── ui/
    │   │   ├── primitives.tsx    Icon, Button, IconButton, Card, CardHeader, Divider, Badge,
    │   │   │                     StatusDot, Input, SearchInput, Textarea, Select, Field, Kbd,
    │   │   │                     Switch, Segmented, Tabs, Callout, EmptyState
    │   │   ├── visuals.tsx       LogoMark, Logo, Avatar, AgentAvatar, ActorAvatar, AvatarStack,
    │   │   │                     FileIcon, ProgressBar, UsageBar, Gauge, Heatmap, HeatLegend,
    │   │   │                     ChunkGrid, LiveStamp, Stat
    │   │   ├── overlays.tsx      Modal, Popover, MenuItem, Toaster
    │   │   └── index.ts          Import everything from here: '../components/ui'
    │   ├── layout/
    │   │   ├── AppShell.tsx      Frame, keyboard shortcuts, live transfer ticker
    │   │   ├── TopBar.tsx        Sidebar toggle, search, drive chip, notifications, account
    │   │   ├── Sidebar.tsx       Logo + workspace, main nav, promo, storage, bottom links
    │   │   └── Page.tsx          Page, PageHeader, SplitView
    │   ├── assign/AssignForm.tsx Reusable "assign to person or agent" form
    │   ├── docs/                 Markdown (renderer), BlockEditor, PasteMarkdownModal
    │   └── modals/
    │       ├── AppModals.tsx     AssignFileModal, DropFilesModal, InviteTeamModal, ConnectAgentModal
    │       └── SettingsModal.tsx Settings window (10 sections)
    └── pages/                    One file per route (see §4.4)
```

**Stack:** React 19, TypeScript, Vite, Tailwind CSS v4 (tokens via `@theme`), Zustand, React Router (hash router), Recharts, Hugeicons (`@hugeicons/core-free-icons` + `@hugeicons/react`). The app runs inside Tauri v2.

---

## 3. Design tokens

All tokens are defined once in `src/index.css` under `@theme`. Tailwind turns each `--color-x` into classes such as `bg-x`, `text-x` and `ring-x`. **Never hard-code a hex value in a component** when a token exists.

### 3.1 Surfaces

| Token | Hex | Class examples | Use for |
| :--- | :--- | :--- | :--- |
| `frame` | `#F2F0EB` | `bg-frame` | App background behind the sidebar and top bar; Settings rail |
| `panel` | `#FBFAF8` | `bg-panel` | The big rounded main panel; table row hover |
| `card` | `#F4F2ED` | `bg-card` | Default cards, grouped settings, table headers |
| `card-hover` | `#EFECE6` | `hover:bg-card-hover` | Clickable card hover |
| `white` | `#FFFFFF` | `bg-white` | Tables, inputs, popovers, modals, cards inside cards |
| `pill` | `#E8E4DC` | `bg-pill` | Active nav item, segmented background, soft buttons |
| `pill-strong` | `#DFDAD0` | `bg-pill-strong` | Soft button hover, neutral counters |
| `line` | `#E6E2DA` | `ring-line`, `border-line` | Default borders and dividers |
| `line-strong` | `#D8D3C9` | `ring-line-strong` | Input borders, selected rows, dashed drop zones |

**Layering rule:** frame → panel → card → white. A white element can sit on a card, and a card can sit on the panel. Don't put a card colour on a card.

### 3.2 Ink (text)

| Token | Hex | Use for |
| :--- | :--- | :--- |
| `ink` | `#1C1C1A` | Titles, primary text, **primary buttons**, toggles that are on |
| `ink-2` | `#3A3936` | Body text, nav items, secondary labels |
| `muted` | `#73716B` | Subtitles, helper text, metadata, timestamps |
| `faint` | `#A6A39C` | Placeholders, disabled, decorative separators |

### 3.3 Brand (cobalt from the logo)

| Token | Hex | Use for |
| :--- | :--- | :--- |
| `brand-50` | `#F1F5FF` | Selected table row, info callout background |
| `brand-100` | `#E4ECFF` | Agent avatar background, brand badge |
| `brand-200` | `#CCDBFF` | Gauge track, pale bars, search highlight |
| `brand-300` | `#A6C0FF` | Light bars, focus ring hover |
| `brand-400` | `#739DFF` | Focus ring (`focus:ring-brand-400`) |
| `brand-500` | `#3D78FF` | Mid bars, focus outline |
| `brand-600` | `#0B5FFF` | **The logo colour.** Progress bars, live dots, count pills, brand buttons |
| `brand-700` | `#0A4ED6` | Strong bars, gauge fill, links |
| `brand-800` | `#0B3FA8` | Text on brand backgrounds |
| `brand-900` | `#0B1F4D` | Darkest heatmap cell, text on highlight |

To re-theme the accent, change only the `--color-brand-*` scale.

### 3.4 Status colours

| Family | Tokens | Meaning |
| :--- | :--- | :--- |
| **ok** (green) | `ok-bg #E1F3E7`, `ok-ink #22764A`, `ok-dot #2FA35F` | Done, current, merged, connected, working |
| **warn** (amber) | `warn-bg #FCF0DC`, `warn-line #F0D19D`, `warn-ink #8F5B14` | Needs review, stale or outdated source |
| **bad** (red) | `bad-bg #FBE4E1`, `bad-ink #B2392F`, `bad-dot #E0524A` | Conflict, blocked, destructive, unread badge |
| **lav** (lavender) | `lav-bg #EFE5FB`, `lav-ink #6A3FA3`, `lav-line #C3A3EA` | Plan badges (Team, Pro), "Needs review" assignments, **selected option cards**, superseded |
| **heat** | `heat-0 #EAE7E0`, `streak #F2C796` | Empty progress track and heatmap cell, current-streak outline |

### 3.5 Typography

| Role | Classes | Example |
| :--- | :--- | :--- |
| Page title | `text-[22px] font-medium tracking-[-0.025em]` | "Home", "Drops" |
| Settings / hero title | `font-serif text-[34px] font-normal tracking-[-0.02em]` | "Storage & Sync", "Search everything" |
| Card title (large) | `text-[21px] font-medium tracking-[-0.02em]` via `CardHeader` | "Incoming drops" |
| Card title (small) | `text-[15px] font-medium` via `CardHeader size="md"` | "Throughput" |
| Big number | `Stat`: `text-[27px] font-medium tracking-[-0.035em] tabular-nums` | "412 MB/s" |
| **Eyebrow label** | `.eyebrow` (10.5px, uppercase, `0.1em` tracking, muted) | "SWARM SPEED" |
| Body | `text-[13.5px] text-ink-2` (14px for list titles) | |
| Meta | `text-[12.5px] text-muted` (12px minimum) | "Maya Chen · 2.1 GB" |
| Code, paths, hashes | `font-mono text-[12.5px]` | `drive_search`, `b3:9f2c…` |

Fonts: **Inter** for everything; **Newsreader** (serif) only for Settings section titles and the Search hero. Numbers that change get `tabular-nums`.

### 3.6 Shape, space, depth and motion

| Thing | Value |
| :--- | :--- |
| Radius | Cards `14px`; list rows and inputs `10–13px`; buttons `9px` (md); modals `18px`; main panel `16px`; badges `6px`; avatars round (people) or `30%` (agents, file icons) |
| Card padding | `p-5` (20px). Detail panels `p-6`. Page `px-10 pt-8` (`Page`) or `px-8 pt-8` (split pages) |
| Gaps | Grid of cards `gap-4`; stacked sections `space-y-4`/`mt-4`; inline controls `gap-2`/`gap-3` |
| Borders | Use `ring-1 ring-inset ring-line` on cards, not `border`, so sizes stay exact |
| Shadows | Only `shadow-soft` (tiny lift) and `shadow-pop` (modals, popovers, toasts) |
| Motion | `animate-pop` (modals, popovers), `animate-fade` (detail panels), `animate-live` (live dots). All respect reduced motion. Keep transitions at 150–500 ms |

### 3.7 Icons

- Use **Hugeicons only**, through `<Icon icon={...} size={...} />`. Check a name exists in `node_modules/@hugeicons/core-free-icons/dist/types/index.d.ts` before using it.
- Sizes: nav `19`; buttons `16` (14 for `xs`, 18 for `lg`); inline with text `13–15`; empty states `22`; stroke width stays `1.7`.
- File types always use `<FileIcon kind="..." />` (coloured tile). Never draw a bare file icon for a file row.

---

## 4. App layout

```text
┌───────────────────────────────────────────────────────────────────────────┐
│ TopBar (52px, bg-frame, draggable)                                         │
│ [≡] [Search files, lines, agents…  Ctrl K]   …   [● ~/AgentDrop] [🔔3] [MC] │
├──────────────┬────────────────────────────────────────────────────────────┤
│ Sidebar      │ Main panel: bg-panel, rounded-16, ring-line                │
│ 244px        │ ┌───────────────────────────────────────┬────────────────┐ │
│ (64 when     │ │ Page content (scrolls)                │ Detail panel   │ │
│ collapsed)   │ │ PageHeader                            │ 400–480px      │ │
│              │ │ Cards / lists                         │ (optional)     │ │
│ Logo + team  │ └───────────────────────────────────────┴────────────────┘ │
│ Nav          │                                                            │
│ Promo card   │                                                            │
│ Storage      │                                                            │
│ Invite/Set/? │                                                            │
└──────────────┴────────────────────────────────────────────────────────────┘
```

### 4.1 Window size
- **Minimum window: 1200 × 760.** Design for 1440 × 900.
- The only breakpoint is `xl` (1280px). Below it, multi-column card rows collapse (see the Home page grids). Detail panels stay fixed-width; the list beside them shrinks.

### 4.2 Top bar
Sidebar toggle, global search button (goes to `/search`), drive mount chip (click to toggle), notifications popover, and the account popover. Don't add page-specific actions here; they belong in the `PageHeader`.

### 4.3 Sidebar
- **Top:** `LogoMark` + "AgentDrop" + lavender plan badge + workspace name. Clicking it opens the workspace switcher.
- **Main nav (in this order):** Home, Drops, Assignments, Files, Docs, Branches, Agents, Search, Audit log.
  - A count pill shows how many items need attention. Blue (`hot`) means live activity (Drops); grey means a plain count.
- **Bottom:** "Agents are free" promo card (dismissible, opens Connect agent), storage meter (opens Settings → Storage), then Invite your team, Settings, Help.
- **Collapsed (64px):** icons only, with a blue dot instead of a count.

### 4.4 Routes

| Route | Page | Pattern | Purpose |
| :--- | :--- | :--- | :--- |
| `/` | `HomePage` | Dashboard | Live overview and what needs me |
| `/drops` | `DropsPage` | List + detail | Live transfers, chunk swarm, inline assign |
| `/assignments` | `AssignmentsPage` | Board + detail | Needs review → In progress → Approved |
| `/files`, `/files/:folderId` | `FilesPage` | Cards / table + detail | Shared folders, file explorer, versions, lineage |
| `/docs`, `/docs/:docId` | `DocsPage` | Document | Shared notes: paste markdown, edit, sync offline → online |
| `/branches` | `BranchesPage` | List + detail | Review agent branches: merge or discard |
| `/agents` | `AgentsPage` | Table + detail | Connected agents, access, MCP |
| `/search` | `SearchPage` | Centered tool | Search inside files, files, people |
| `/audit` | `AuditLogPage` | Full-width table | Immutable log of every action |
| Settings | `SettingsModal` | Modal window | Opened from the sidebar, account menu or `Ctrl ,` |

Query params pre-select an item: `/branches?b=<id>`, `/assignments?a=<id>`.

---

## 5. Page patterns

Pick one of these patterns. **Don't invent a new layout** unless none fits.

### A. Dashboard (Home)
`<Page>` → `<PageHeader title subtitle actions aside />` → rows of `Card`s in a grid.
- Row 1: 2–3 headline cards, each a `Stat` (big number + eyebrow) plus one visual (Gauge, mini list, split bar).
- Row 2: wide content cards, such as `UsageBar` lists or a `Heatmap`.
- Row 3: action list ("Needs your review"), with buttons on the right of each row.
- Grids: `grid-cols-2 xl:grid-cols-[…]`, `gap-4`, `mt-4` between rows.

### B. List + detail (Drops, Files explorer, Branches, Agents, Assignments)
```tsx
<div className="flex h-full min-h-0">
  <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
    <PageHeader ... tabs={<Tabs .../>} />
    {/* optional 3 mini stat tiles, then filters: Segmented + SearchInput */}
    {/* list rows or table */}
  </div>
  {selected && (
    <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
      <Detail key={selected.id} ... />
    </aside>
  )}
</div>
```
- Select the first item by default so the panel is never empty on first load.
- Detail panel order: **header** (big icon, title, badge, close) → **primary actions** → **warnings** (`Callout`) → **content cards** → **footer actions**.
- Use `w-[400px]` normally and `w-[460–480px]` when the panel shows diffs or charts.
- Selected row: `bg-card ring-1 ring-inset ring-line-strong` (lists) or `bg-brand-50` (tables).

### C. Board (Assignments)
Three `bg-card` columns, one per status, each with a status `Badge` + count, and white cards inside. Clicking a card opens the detail panel.

### D. Data table (Files explorer, Agents, Audit log)
```tsx
<div className="overflow-hidden rounded-[14px] bg-white ring-1 ring-line">
  <div className="grid grid-cols-[...] gap-3 border-b border-line bg-card px-4 py-2.5 text-[12px] font-medium text-muted">…headers…</div>
  {rows.map(r => <button className="grid grid-cols-[...] … border-b border-line px-4 py-3 last:border-0 hover:bg-panel">…</button>)}
</div>
```
Use CSS grid with the same `grid-cols-[...]` template on the header and the rows. The first column holds an icon or avatar plus a name. Put an `EmptyState` inside the table when it's filtered to nothing.

### E. Centered tool (Search)
`<Page className="max-w-[920px]">`, a serif hero title, a large 56px input, a `Segmented` scope switch, then grouped results with `.eyebrow` section labels.

### F. Document (Docs)
Three columns: a **248px page list** (title, one-line subtitle, search, pages grouped by folder), the **document** (a 56px header bar with breadcrumb, presence avatars, sync status, mode switch and details toggle, then a centered `max-w-[760px]` article), and an optional **288px details panel** (sync card, here now, outline, history, file path, Export and Assign).
- Inside a document, `#` headings use the serif; `##` and below use medium sans.
- Editing is click-a-block. `Esc` closes it, `Ctrl+Enter` adds a block, and the "Add" row inserts block types.
- **Sync status is always visible:** "Saving…" (blue live dot) → "Synced" (green) → amber "Offline · N changes waiting" with a **Go online** button.
- A conflict never overwrites: keep a copy and explain it with an amber `Callout`.
- Render user markdown only with `components/docs/Markdown.tsx`. Never use `dangerouslySetInnerHTML`; links allow `http`, `https` and `mailto` only.

### G. Settings window
`SettingsModal` (1000 × 680): a `bg-frame` rail with grouped nav (SETTINGS / ACCOUNT), a serif section title, and content built from `Section` → `Group` → `Row`/`ToggleRow`. Option choices use **selectable cards** (selected: `bg-lav-bg/60 ring-2 ring-lav-line` + check). Footer: "Changes apply right away." + black **Save and close**.

---

## 6. Component catalog

Import everything from `src/components/ui`. Extend these components; don't copy their styles into pages.

### Actions
| Component | Key props | Use |
| :--- | :--- | :--- |
| `Button` | `variant`: `primary` (black, main action), `secondary` (white outline), `soft` (beige), `ghost` (text), `brand` (blue, rare), `danger` (red outline); `size`: `xs/sm/md/lg`; `icon`, `iconRight`, `block` | **One `primary` per view area.** Destructive actions use `danger`, never `primary`. |
| `IconButton` | `icon`, `label` (required, used for tooltip and a11y), `badge`, `active` | Toolbar and close buttons |

### Containers and structure
| Component | Use |
| :--- | :--- |
| `Card` (`tone`: `soft`/`white`/`outline`; `onClick` makes it a button; `padded`) | Every grouped block |
| `CardHeader` (`title`, `eyebrow`, `action`, `size`) | Card title row; the eyebrow goes on the right, e.g. "LIVE \| 3 ACTIVE" |
| `Divider` | Thin rule inside a card, under a `Stat` |
| `Page`, `PageHeader`, `SplitView` (from `layout/Page`) | Page scaffolding |

### Data display
| Component | Use |
| :--- | :--- |
| `Stat` (`value`, `label`, `hint`) | Big number + eyebrow |
| `Badge` (`tone`: neutral, brand, ok, warn, bad, lav, ink; `icon`, `dot`) | Statuses, plans, permissions |
| `StatusDot` (`tone`: ok, idle, warn, bad, brand; `live`) | Presence and live activity |
| `ProgressBar` (`value`, `paused`, `tone`, `height`) | Transfers and quotas |
| `UsageBar` (`percent`, `caption`, `icon`, `trailing`) | Flow-style bar with the % inside and an UPPERCASE caption. Use for ranked shares (sources, drops) |
| `Gauge` (`value`, `label`, `sub`) | One headline ratio |
| `Heatmap` + `HeatLegend` | Activity over weeks |
| `ChunkGrid` (`progress`, `shares`) | Where a file's chunks came from |
| `LiveStamp` | Rotating circular "LIVE · P2P" badge, Home header only |
| `FileIcon` (`kind`, `size`) | Every file or folder |
| `Avatar` (`name`, `initials`, `online`), `AgentAvatar` (`working`), `ActorAvatar` (`type`), `AvatarStack` | People are round; agents are robot tiles |
| `EmptyState` (`icon`, `title`, `body`, `action`) | Every list that can be empty |
| `Callout` (`tone`: warn, info, ok, bad; `title`, `action`) | Inline warnings, explanations and results |

### Inputs
| Component | Use |
| :--- | :--- |
| `Input`, `Textarea`, `Select`, `Field` (label + hint) | Forms; always wrap in `Field` inside modals |
| `SearchInput` (`value`, `onChange`, `shortcut`) | Every list filter; has a clear button |
| `Switch` (`checked`, `onChange`, `label` required) | On/off settings; black when on |
| `Segmented` | **Filters** and small mode switches (All / Local / Cloud) |
| `Tabs` | **Views** of the same object (Incoming / Outgoing / Completed, Details / Versions) |
| `Kbd` | Keyboard hints |

### Overlays
| Component | Use |
| :--- | :--- |
| `Modal` (`title`, `subtitle`, `footer`, `width`, `bare`) | Focused tasks: assign, drop, invite, connect, compare. Footer: secondary left of primary, right-aligned |
| `Popover` + `MenuItem` | Menus anchored to a button (account, notifications, workspace) |
| `Toaster` + `store.showToast(msg)` | Confirmation after **every** action that changes something |

### Feature components
| Component | Use |
| :--- | :--- |
| `Markdown`, `MarkdownBlock` (`components/docs`) | Safe rendering of markdown with task checkboxes, tables, code and @mentions |
| `BlockEditor` (`content`, `onChange`) | Click-to-edit markdown page |
| `PasteMarkdownModal` | Paste or drop `.md`, preview, create or append |
| `AssignForm` | Any place that assigns a file: @-mention picker (agents + people), status, note |
| `AssignFileModal` | Open with `openAssignModal({ fileName, folderPath, fileId, folderId, kind })` |
| `DropFilesModal` | `openDropModal(folderId?)` |
| `InviteTeamModal`, `ConnectAgentModal` | `setInviteOpen(true)`, `setConnectAgentOpen(true)` |
| `SettingsModal` | `openSettings('storage')`; the section ids are in `SettingsSection` |

---

## 7. Status language

**Always take colours from `src/lib/tokens.ts`.** The same word must look the same everywhere.

| Object | Status | Tone | Map |
| :--- | :--- | :--- | :--- |
| File | Current | ok | `FILE_STATUS_TONE` |
| | On demand | neutral | |
| | Needs review | warn | |
| | Superseded (outdated) | lav | |
| Assignment | Needs review | lav | `ASSIGNMENT_STATUS_TONE` |
| | In progress | brand | |
| | Approved | ok | |
| Branch | Ready for review | brand | `BRANCH_STATUS_TONE` |
| | Running | neutral + live dot | |
| | Conflict | bad | |
| | Merged | ok | |
| | Discarded | neutral | |
| Agent | Working / Idle | `StatusDot` ok (live) / idle | |
| Permission | Read / Append / Write / Branch only | neutral / lav / ok / brand | |
| Transfer source | LAN, WAN, S3/R2, Relay | `SOURCE_SWATCH` in order | |

Special warnings:
- **Stale plan (Planfence):** amber `Callout`, title "Built from an outdated file" or "Source changed", and a fix action ("Re-run on latest", "Ask to redo", "Mark current").
- **Conflict:** red `Callout` that says nothing is lost (a `.conflict.<actor>` copy is kept).
- **Blocked secret:** red; always say "Nothing left your device".

---

## 8. Interaction rules

1. **Every action gives feedback.** Call `showToast()` in the store action, in past tense: "Merged task-128 (4 files)".
2. **Lists select their first item** and show it in the detail panel.
3. **Filters:** `Segmented` + `SearchInput` above the list, left-aligned. Show counts in segments.
4. **Empty states** always explain why the list is empty and offer the next action.
5. **Risky actions** (Discard, Disconnect, Delete) use `variant="danger"`, sit on the left, and are never the primary button. Disable merge while a branch is running, stale or in conflict.
6. **Escape** closes modals and popovers; clicking outside closes popovers.
7. **Keyboard:** `Ctrl/Cmd K` search, `Ctrl/Cmd ,` settings, `Ctrl/Cmd \` sidebar. List new shortcuts in Settings → General.
8. **Live data** ticks every 1.5 s (`tickTransfers` in `AppShell`). Use `transition-[width]` on bars so the movement is smooth.
9. **Accessibility:** icon-only buttons need `label`/`aria-label`; switches need `label`; use real `<button>` elements; keep focus rings (global `:focus-visible`); minimum text size is 11px.
10. **Drag region:** the top bar has `data-tauri-drag-region`. Don't place interactive elements over empty drag space.

---

## 9. Writing style

| Rule | Good | Bad |
| :--- | :--- | :--- |
| Plain words for non-engineers | "Each agent works on its own safe copy." | "CoW branch isolation per session." |
| Sentence case | "Connect agent" | "Connect Agent" |
| One-line subtitle under every page title | "Files arriving and leaving, live." | (none) |
| Explain the benefit, not the tech | "Encrypted on the sender's device. Relays never see the content." | "E2E ChaCha20 chunks." |
| Names of things users see | Drops, Assignments, Branches, Agents, Guardrails, Planfence | Transfers v2, Jobs |
| Numbers | "2.1 GB", "92 MB/s", "9s left", "68%" | "2147483648 bytes" |
| Agents | Show the handle (`@marketing-writer`) and the tool (Claude Code) | "Bot 3" |
| Keep the promise visible | "Agents are always free." | |

Technical words (MCP, BLAKE3, QUIC, R2) may appear as secondary detail, in eyebrows, mono text or settings. They are never the only explanation.

---

## 10. State and data

- **Main store:** `useWorkspaceStore` (Zustand). It holds the data (folders, files, transfers, assignments, agents, teammates, branches, audit, notifications, settings), the UI state (sidebar, modals, settings section, toast) and every action.
- **Components don't mutate data directly.** Add an action to the store that updates state **and** calls `showToast`.
- **Docs** have their own `useDocsStore`, because their data comes from the sync engine. It still shows feedback through `showToast`. Don't add more stores without a similar reason.
- **Types** live in `types/workspace.ts`. Add a type before adding data.
- **Mock data** lives in `data/mockData.ts`. Make it realistic: real-looking names, sizes and times; a mix of people and agents; at least one warning case.
- `useAssignee(id)` resolves an id to a person or an agent.
- Select only what you need when it's convenient: `useWorkspaceStore((s) => s.agents)`.
- **Never filter or map inside a selector.** `useWorkspaceStore((s) => s.files.filter(…))` returns a new array on every render and crashes the page with "Maximum update depth exceeded". Select the array, then filter it in the component. (`s.agents.find(…)` is fine because it returns an existing object.)

---

## 11. Recipes

### 11.1 Add a new page

1. **Types:** add the data shape to `types/workspace.ts`.
2. **Data:** add `INITIAL_X` to `data/mockData.ts`, then add it to the store with its actions (each action calls `showToast`).
3. **Page:** create `src/pages/XPage.tsx` from the pattern that fits (§5). Skeleton for list + detail:

```tsx
import { PlusSignIcon } from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { PageHeader } from '../components/layout/Page'
import { Button, EmptyState, SearchInput, Segmented } from '../components/ui'
import { useWorkspaceStore } from '../store/useWorkspaceStore'

export function XPage() {
  const items = useWorkspaceStore((s) => s.items)
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(items[0]?.id ?? null)
  const shown = items.filter((i) => i.name.toLowerCase().includes(query.toLowerCase()))
  const selected = items.find((i) => i.id === selectedId)

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="X"
          subtitle="One plain sentence about what this page is for."
          actions={<Button variant="primary" icon={PlusSignIcon}>New x</Button>}
        />
        <div className="mb-4 flex items-center gap-3">
          {/* <Segmented … /> */}
          <SearchInput value={query} onChange={setQuery} placeholder="Search x" className="w-[260px]" />
        </div>
        {/* rows … */}
        {shown.length === 0 && <EmptyState icon={PlusSignIcon} title="No x yet" body="Why it is empty and what to do." />}
      </div>
      {selected && (
        <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          {/* <XDetail key={selected.id} x={selected} /> */}
        </aside>
      )}
    </div>
  )
}
```

4. **Route:** add `<Route path="/x" element={<XPage />} />` in `App.tsx`.
5. **Nav:** add `{ to: '/x', label: 'X', icon: SomeIcon, count? }` to the `main` array in `Sidebar.tsx`, in a sensible order.
6. **Status colours:** if the object has statuses, add `X_STATUS_TONE` to `lib/tokens.ts` and to §7 of this file.
7. **Check:** `npx tsc -b`, `npx oxlint src`, then look at it at 1440 × 900 and 1200 × 760.

### 11.2 Add a settings section
1. Add the id to `SettingsSection` in `types/workspace.ts`.
2. In `SettingsModal.tsx`, add it to `NAV` (with an icon), write `function XSection()` using `Section` → `Group` → `Row`/`ToggleRow`, and add it to `TITLES` and the `body` map.
3. Store any value in `AppSettings` + `DEFAULT_SETTINGS`, and change it with `updateSettings`.

### 11.3 Add a modal
Put it in `components/modals/`, keep its open state in the store (`xOpen` + `setXOpen`), mount it once in `App.tsx`, and use `Modal` with a `title`, a `subtitle` that explains the outcome, and a `footer` (Cancel + one primary).

### 11.4 Add a dashboard card
`<Card><Stat … /><Divider className="my-3.5" />…</Card>` or `<Card><CardHeader title eyebrow />…</Card>`. Reuse `UsageBar`, `Gauge`, `Heatmap` or `ProgressBar` before drawing anything new. Charts use Recharts with brand colours (`#0B5FFF` primary series, `#A6C0FF` secondary), no vertical grid lines and 11px muted ticks.

---

## 12. Do and don't

| Do | Don't |
| :--- | :--- |
| Use tokens (`bg-card`, `text-muted`, `ring-line`) | Hard-code hex values or use Tailwind's default palette (`bg-gray-100`, `text-green-600`) |
| Use black primary buttons | Make every button blue |
| Show people as round avatars and agents as robot tiles | Use the same avatar style for both |
| Put a subtitle under every page title | Leave users guessing what a page does |
| Use `FileIcon` for files | Use bare outline icons for file rows |
| Use `Callout` for warnings, with a fix action | Show a warning with no next step |
| Reuse `AssignForm` everywhere assignment happens | Build a second assign picker |
| Keep one primary action per area | Put two black buttons side by side |
| Use Hugeicons through `Icon` | Mix in another icon set or emoji |
| Toast after changes | Change data silently |

---

## 13. Checklist before you finish

- [ ] It follows one of the page patterns in §5.
- [ ] The title has a plain-language subtitle.
- [ ] It uses only tokens and `ui` components; no new hex values or copied styles.
- [ ] Status colours come from `lib/tokens.ts`.
- [ ] People and agents are visually different.
- [ ] Every list has search or filters (if it can grow), a selected default and an empty state.
- [ ] Every action shows a toast; risky actions are `danger` and explained.
- [ ] Icon buttons and switches have labels; Escape closes overlays.
- [ ] `npx tsc -b` and `npx oxlint src` pass.
- [ ] It looks right at 1440 × 900 and at the 1200 × 760 minimum.
- [ ] This file is updated if you added a component, token, status or pattern.

---

## 14. Visual references

| File | What to take from it |
| :--- | :--- |
| [logo-d-sliced-drop.png](logo-d-sliced-drop.png) | Logo. The code version is `LogoMark` in `visuals.tsx` |

The concept mockups this design was built from (Home overview, Drops & Assign, Settings, and the Flow references) used to live in `docs/ui/`. That folder is no longer in the repository, so **the running app is the visual reference**.
