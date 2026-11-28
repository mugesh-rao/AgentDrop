import { create } from 'zustand'
import { CURRENT_USER } from '../data/mockData'
import { INITIAL_DOCS } from '../data/mockDocs'
import { loadPending, loadShared, onRemoteDoc, publishDoc, reconcile, savePending, type PendingEdit } from '../lib/docsSync'
import { titleFrom } from '../lib/markdown'
import type { DocItem } from '../types/workspace'
import { useWorkspaceStore } from './useWorkspaceStore'

/*
 * Docs live in their own store because their data comes from the sync engine, not the demo workspace.
 * UI feedback still goes through the workspace store's toast.
 */
interface DocsStore {
  docs: DocItem[]
  online: boolean
  saving: boolean
  pending: Record<string, PendingEdit>
  lastSynced: string

  editDoc: (id: string, patch: Partial<Pick<DocItem, 'content' | 'title'>>) => void
  createDoc: (folderId: string, content?: string, title?: string) => string
  appendToDoc: (id: string, markdown: string) => void
  setOnline: (online: boolean) => void
}

const toast = (message: string) => useWorkspaceStore.getState().showToast(message)
const now = () => new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })

const initialPending = loadPending()
const initialShared = loadShared(INITIAL_DOCS)
/** Unsent edits survive a reload, so show them on top of the shared copy. */
const initialDocs = [
  ...Object.values(initialPending)
    .map((p) => p.doc)
    .filter((d) => !initialShared.some((s) => s.id === d.id)),
  ...initialShared.map((d) => initialPending[d.id]?.doc ?? d),
]

let savingTimer = 0

export const useDocsStore = create<DocsStore>((set, get) => {
  /** Apply a local change: publish it now, or queue it while offline. */
  const apply = (doc: DocItem, previous?: DocItem) => {
    const { online, pending, docs } = get()
    const nextDocs = previous ? docs.map((d) => (d.id === doc.id ? doc : d)) : [doc, ...docs]
    if (online) {
      publishDoc(doc, INITIAL_DOCS)
      window.clearTimeout(savingTimer)
      savingTimer = window.setTimeout(() => set({ saving: false, lastSynced: now() }), 600)
      set({ docs: nextDocs, saving: true })
      return
    }
    const existing = pending[doc.id]
    const nextPending = {
      ...pending,
      [doc.id]: { base: existing ? existing.base : (previous?.content ?? null), doc, changes: (existing?.changes ?? 0) + 1 },
    }
    savePending(nextPending)
    set({ docs: nextDocs, pending: nextPending })
  }

  return {
    docs: initialDocs,
    // Unsent edits mean this tab was offline: stay offline until the person reconnects.
    online: Object.keys(initialPending).length === 0,
    saving: false,
    pending: initialPending,
    lastSynced: 'just now',

    editDoc: (id, patch) => {
      const previous = get().docs.find((d) => d.id === id)
      if (!previous) return
      if ((patch.content ?? previous.content) === previous.content && (patch.title ?? previous.title) === previous.title) return
      apply({ ...previous, ...patch, updatedAt: `Today at ${now()}`, updatedBy: CURRENT_USER.name }, previous)
    },

    createDoc: (folderId, content, title) => {
      const body = content?.trim() ? content : `# ${title ?? 'Untitled'}\n\nStart writing, or paste markdown.\n`
      const doc: DocItem = {
        id: `doc-${Date.now()}`,
        title: title?.trim() || titleFrom(body),
        folderId,
        content: body,
        updatedAt: `Today at ${now()}`,
        updatedBy: CURRENT_USER.name,
        presence: [],
        history: [{ id: `h-${Date.now()}`, who: CURRENT_USER.name, type: 'human', note: content ? 'Imported markdown' : 'Created the page', time: `Today, ${now()}` }],
      }
      apply(doc)
      toast(`Created “${doc.title}”`)
      return doc.id
    },

    appendToDoc: (id, markdown) => {
      const previous = get().docs.find((d) => d.id === id)
      if (!previous || !markdown.trim()) return
      apply(
        {
          ...previous,
          content: `${previous.content.trimEnd()}\n\n${markdown.trim()}\n`,
          updatedAt: `Today at ${now()}`,
          updatedBy: CURRENT_USER.name,
          history: [{ id: `h-${Date.now()}`, who: CURRENT_USER.name, type: 'human', note: 'Pasted markdown', time: `Today, ${now()}` }, ...previous.history],
        },
        previous
      )
      toast('Markdown added to the page')
    },

    setOnline: (online) => {
      if (!online) {
        set({ online: false, saving: false })
        toast('You’re offline. Edits are saved on this device.')
        return
      }
      const { pending, docs } = get()
      // Start from the latest shared copy, which includes changes made by others while we were away.
      const shared = loadShared(INITIAL_DOCS)
      const result = reconcile(shared, pending)
      result.publish.forEach((d) => publishDoc(d, INITIAL_DOCS))
      savePending({})
      const sent = Object.keys(pending).length
      set({ online: true, pending: {}, docs: result.docs.length ? result.docs : docs, lastSynced: now() })
      toast(
        result.conflicts
          ? `Back online. ${result.conflicts} page changed on both sides, so your version was kept as a copy.`
          : sent
            ? `Back online. ${sent} ${sent === 1 ? 'page' : 'pages'} synced.`
            : 'Back online'
      )
    },
  }
})

// Live changes from other tabs (stands in for teammates until the daemon exists).
onRemoteDoc((doc) => {
  useDocsStore.setState((s) => {
    if (!s.online) return s // picked up by reconcile() on reconnect
    const exists = s.docs.some((d) => d.id === doc.id)
    return { docs: exists ? s.docs.map((d) => (d.id === doc.id ? doc : d)) : [doc, ...s.docs], lastSynced: now() }
  })
})
