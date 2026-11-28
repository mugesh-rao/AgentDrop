import type { DocItem } from '../types/workspace'

export const INITIAL_DOCS: DocItem[] = [
  {
    id: 'doc-launch-ideas',
    title: 'Q4 launch ideas',
    folderId: 'marketing',
    updatedAt: 'Today at 15:20',
    updatedBy: 'Maya Chen',
    presence: [
      { id: 'tm-alex', name: 'Alex Rivera', type: 'human', activity: 'Reading “Campaign ideas”' },
      { id: 'ag-marketing-writer', name: 'Marketing Writer', type: 'agent', activity: 'Drafting “Email subject lines”' },
    ],
    history: [
      { id: 'h-1', who: 'Maya Chen', type: 'human', note: 'Added the launch timeline table', time: 'Today, 15:20' },
      { id: 'h-2', who: 'Marketing Writer', type: 'agent', note: 'Drafted subject lines', time: 'Today, 14:15' },
      { id: 'h-3', who: 'Alex Rivera', type: 'human', note: 'Created the page', time: 'Yesterday, 17:42' },
    ],
    content: `# Q4 launch ideas

One place for the whole team. Drop rough thoughts here, @marketing-writer turns them into drafts.

## Goals

- [x] Pick the launch date
- [ ] Approve the hero message
- [ ] Record the 60 second demo video

## Campaign ideas

- **"Your team and your agents, one live folder"** as the hero line
- A side-by-side race: AgentDrop vs. a cloud drive with a 20 GB video
- Short clips for each team:
  - Marketing: send raw footage
  - Finance: agents with limits and approvals

## Timeline

| Week | What | Owner |
| :--- | :--- | :--- |
| Nov 30 | Teaser email | @maya |
| Dec 7 | Press kit | @alex |
| Dec 9 | Launch day | everyone |

> Launch moved to **Dec 9**, approved by Priya.

## Email subject lines

1. Send 20 GB before your coffee cools
2. Your agents now have a shared drive
3. No more "final_v7" files

## Handoff note

\`\`\`yaml
task: Draft 3 more subject lines
read_first:
  - Campaign brief.md
open_questions:
  - Is pricing on slide 7 final?
\`\`\`
`,
  },
  {
    id: 'doc-ideas-inbox',
    title: 'Product ideas inbox',
    folderId: 'operations',
    updatedAt: 'Today at 11:02',
    updatedBy: 'Jon Weber',
    presence: [{ id: 'tm-jon', name: 'Jon Weber', type: 'human', activity: 'Editing' }],
    history: [{ id: 'h-4', who: 'Jon Weber', type: 'human', note: 'Added two ideas', time: 'Today, 11:02' }],
    content: `# Product ideas inbox

Paste anything. We sort it every Friday.

## New

- [ ] Context cards on every drop
- [ ] "Send to phone" from the tray
- [ ] Show which files an agent actually used

## Later

- Public share links with an expiry date
- A weekly digest written by @ops-reporter

---

*Rule: one idea per line, add your name if you want to own it.*
`,
  },
  {
    id: 'doc-finance-close',
    title: 'Finance close notes',
    folderId: 'finance',
    updatedAt: 'Yesterday',
    updatedBy: 'Nina Patel',
    presence: [],
    history: [{ id: 'h-5', who: 'Nina Patel', type: 'human', note: 'Closed October items', time: 'Yesterday, 18:10' }],
    content: `# Finance close notes

## November checklist

- [x] Import card statements
- [ ] Reconcile cloud vendors with @finance-agent
- [ ] Lock \`Budget_Q4.csv\`

## Notes

> Agents can **append** rows only. A person approves any edit.
`,
  },
  {
    id: 'doc-sync-rfc',
    title: 'Sync engine RFC',
    folderId: 'operations',
    updatedAt: 'Today at 15:02',
    updatedBy: 'Codex Workspace',
    presence: [{ id: 'ag-codex', name: 'Codex Workspace', type: 'agent', activity: 'Working on a branch' }],
    history: [{ id: 'h-6', who: 'Codex Workspace', type: 'agent', note: 'Updated failure cases', time: 'Today, 15:02' }],
    content: `# Sync engine RFC

## Summary

Docs use a **CRDT** so everyone can edit offline and still end up with the same text.

## Offline flow

1. Save every change on the device
2. Show how many changes are waiting
3. On reconnect, swap only the missing changes

\`\`\`go
type DocUpdate struct {
    DocID string
    Seq   uint64
    Data  []byte // encrypted
}
\`\`\`

Read more at https://yjs.dev
`,
  },
]
