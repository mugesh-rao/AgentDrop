import { create } from 'zustand'
import { getClients } from '../services/dataSource'
import { titleFrom } from '../lib/markdown'
import type { DocItem } from '../types/workspace'
import { useWorkspaceStore } from './useWorkspaceStore'

interface DocsStore {
  docs: DocItem[]
  online: boolean
  saving: boolean
  pending: Record<string, { changes: number }>
  lastSynced: string

  editDoc: (id: string, patch: Partial<Pick<DocItem, 'content' | 'title'>>) => void
  createDoc: (folderId: string, content?: string, title?: string) => string
  appendToDoc: (id: string, markdown: string) => void
  setOnline: (online: boolean) => void
}

const toast = (message: string) => useWorkspaceStore.getState().showToast(message)
const now = () => new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
const actorName = () => useWorkspaceStore.getState().currentUser.name

let savingTimer = 0

export const useDocsStore = create<DocsStore>((set, get) => ({
  docs: [],
  online: true,
  saving: false,
  pending: {},
  lastSynced: 'just now',

  editDoc: (id, patch) => {
    const previous = get().docs.find((d) => d.id === id)
    if (!previous) return
    if ((patch.content ?? previous.content) === previous.content && (patch.title ?? previous.title) === previous.title) return

    const updated: DocItem = {
      ...previous,
      ...patch,
      updatedAt: `Today at ${now()}`,
      updatedBy: actorName(),
    }
    set((s) => ({
      docs: s.docs.map((d) => (d.id === id ? updated : d)),
      saving: true,
    }))
    window.clearTimeout(savingTimer)
    savingTimer = window.setTimeout(() => set({ saving: false, lastSynced: now() }), 500)

    const clients = getClients()
    if (clients) {
      if (patch.title !== undefined && patch.title !== previous.title) {
        void clients.doc.rename({ workspaceId: '', docId: id, title: patch.title }).catch(() => {})
      }
      if (patch.content !== undefined) {
        void clients.doc.importMarkdown({ workspaceId: '', docId: id, markdown: patch.content, mode: 'new' }).catch(() => {})
      }
    }
  },

  createDoc: (folderId, content, title) => {
    const body = content?.trim() ? content : `# ${title ?? 'Untitled'}\n\nStart writing, or paste markdown.\n`
    const docTitle = title?.trim() || titleFrom(body)
    const tempId = `doc-${Date.now()}`
    const doc: DocItem = {
      id: tempId,
      title: docTitle,
      folderId,
      content: body,
      updatedAt: `Today at ${now()}`,
      updatedBy: actorName(),
      presence: [],
      history: [{ id: `h-${Date.now()}`, who: actorName(), type: 'human', note: content ? 'Imported markdown' : 'Created the page', time: `Today, ${now()}` }],
    }
    set((s) => ({ docs: [doc, ...s.docs] }))

    const clients = getClients()
    if (clients) {
      void clients.doc
        .createDoc({ workspaceId: '', folderId, title: docTitle, markdown: body, clientId: tempId })
        .then((res) => {
          if (res.doc) {
            set((s) => ({
              docs: s.docs.map((d) => (d.id === tempId ? { ...d, id: res.doc!.id } : d)),
            }))
          }
        })
        .catch(() => {})
    }

    toast(`Created “${doc.title}”`)
    return doc.id
  },

  appendToDoc: (id, markdown) => {
    const previous = get().docs.find((d) => d.id === id)
    if (!previous || !markdown.trim()) return
    const nextContent = `${previous.content.trimEnd()}\n\n${markdown.trim()}\n`
    set((s) => ({
      docs: s.docs.map((d) =>
        d.id === id
          ? {
              ...d,
              content: nextContent,
              updatedAt: `Today at ${now()}`,
              updatedBy: actorName(),
              history: [
                { id: `h-${Date.now()}`, who: actorName(), type: 'human', note: 'Pasted markdown', time: `Today, ${now()}` },
                ...d.history,
              ],
            }
          : d
      ),
    }))
    const clients = getClients()
    if (clients) {
      void clients.doc.importMarkdown({ workspaceId: '', docId: id, markdown, mode: 'append' }).catch(() => {})
    }
    toast('Markdown added to the page')
  },

  setOnline: (online) => {
    set({ online })
  },
}))
