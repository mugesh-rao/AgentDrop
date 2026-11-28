/*
 * DEMO SYNC for the Docs screen. It lets two tabs of the same browser behave like two devices:
 *  - localStorage holds the "shared copy" (later: the agentdropd daemon),
 *  - BroadcastChannel announces changes live (later: WebSocket),
 *  - sessionStorage keeps unsent offline edits per tab.
 * It syncs whole documents. The real engine (Yjs) is described in docs/Tech/Docs-Plan.md.
 */
import type { DocItem } from '../types/workspace'

const SHARED_KEY = 'agentdrop.docs.shared.v1'
const PENDING_KEY = 'agentdrop.docs.pending.v1'

export interface PendingEdit {
  /** The shared content this tab started editing from. `null` for a doc created offline. */
  base: string | null
  doc: DocItem
  changes: number
}

function read<T>(storage: () => Storage, key: string, fallback: T): T {
  try {
    const raw = storage().getItem(key)
    return raw ? (JSON.parse(raw) as T) : fallback
  } catch {
    return fallback
  }
}

function write(storage: () => Storage, key: string, value: unknown) {
  try {
    storage().setItem(key, JSON.stringify(value))
  } catch {
    // Storage can be blocked or full; the screen keeps working in memory.
  }
}

export const loadShared = (fallback: DocItem[]) => read(() => localStorage, SHARED_KEY, fallback)
export const loadPending = () => read<Record<string, PendingEdit>>(() => sessionStorage, PENDING_KEY, {})
export const savePending = (pending: Record<string, PendingEdit>) => write(() => sessionStorage, PENDING_KEY, pending)

const channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel('agentdrop-docs')

/** Save one doc to the shared copy and tell other tabs. */
export function publishDoc(doc: DocItem, seed: DocItem[]) {
  const shared = loadShared(seed)
  const next = shared.some((d) => d.id === doc.id) ? shared.map((d) => (d.id === doc.id ? doc : d)) : [doc, ...shared]
  write(() => localStorage, SHARED_KEY, next)
  channel?.postMessage({ type: 'doc', doc })
}

export function onRemoteDoc(handler: (doc: DocItem) => void) {
  if (!channel) return () => {}
  const listener = (e: MessageEvent) => {
    if (e.data?.type === 'doc') handler(e.data.doc as DocItem)
  }
  channel.addEventListener('message', listener)
  return () => channel.removeEventListener('message', listener)
}

/**
 * Merge offline edits into the shared copy.
 * - Only we changed it → our version wins.
 * - Both changed it → the shared version stays and ours is kept as a conflict copy. Nothing is lost.
 */
export function reconcile(shared: DocItem[], pending: Record<string, PendingEdit>) {
  const docs = [...shared]
  const publish: DocItem[] = []
  let conflicts = 0
  for (const edit of Object.values(pending)) {
    const i = docs.findIndex((d) => d.id === edit.doc.id)
    const remote = i >= 0 ? docs[i] : undefined
    const remoteChanged = !!remote && remote.content !== edit.base && remote.content !== edit.doc.content
    if (!remote) {
      docs.unshift(edit.doc)
      publish.push(edit.doc)
    } else if (!remoteChanged) {
      docs[i] = edit.doc
      publish.push(edit.doc)
    } else {
      const copy: DocItem = {
        ...edit.doc,
        id: `${edit.doc.id}-conflict-${Date.now()}`,
        title: `${edit.doc.title} (your offline copy)`,
        conflictOf: edit.doc.id,
        presence: [],
      }
      docs.splice(i + 1, 0, copy)
      publish.push(copy)
      conflicts += 1
    }
  }
  return { docs, publish, conflicts }
}
