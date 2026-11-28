import {
  Alert02Icon,
  ClipboardPasteIcon,
  Copy01Icon,
  Download04Icon,
  LockIcon,
  Note01Icon,
  PlusSignIcon,
  SidebarRightIcon,
  UserAdd01Icon,
  Wifi01Icon,
  WifiDisconnected01Icon,
} from '@hugeicons/core-free-icons'
import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { BlockEditor } from '../components/docs/BlockEditor'
import { PasteMarkdownModal } from '../components/docs/PasteMarkdownModal'
import {
  ActorAvatar,
  AvatarStack,
  Badge,
  Button,
  Callout,
  Card,
  EmptyState,
  Icon,
  IconButton,
  SearchInput,
  Segmented,
  StatusDot,
  Switch,
} from '../components/ui'
import { cn } from '../lib/cn'
import { headingsOf, wordCount } from '../lib/markdown'
import { useDocsStore } from '../store/useDocsStore'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import type { DocItem } from '../types/workspace'

function SyncChip() {
  const { online, saving, pending, setOnline } = useDocsStore()
  const waiting = Object.values(pending).reduce((n, p) => n + p.changes, 0)
  if (!online) {
    return (
      <span className="flex items-center gap-2">
        <Badge tone="warn" icon={WifiDisconnected01Icon} className="!h-7 !px-2.5">
          Offline · {waiting} {waiting === 1 ? 'change' : 'changes'} waiting
        </Badge>
        <Button size="xs" variant="primary" onClick={() => setOnline(true)}>
          Go online
        </Button>
      </span>
    )
  }
  return (
    <span role="status" className="flex h-7 items-center gap-2 rounded-full bg-white px-3 text-[12.5px] font-medium text-ink-2 ring-1 ring-line">
      <StatusDot tone={saving ? 'brand' : 'ok'} live={saving} />
      {saving ? 'Saving…' : 'Synced'}
    </span>
  )
}

function DocList({ activeId, onNew, onPaste }: { activeId?: string; onNew: () => void; onPaste: () => void }) {
  const navigate = useNavigate()
  const docs = useDocsStore((s) => s.docs)
  const pending = useDocsStore((s) => s.pending)
  const folders = useWorkspaceStore((s) => s.folders)
  const [query, setQuery] = useState('')
  const q = query.toLowerCase()
  const shown = docs.filter((d) => !q || `${d.title} ${d.content}`.toLowerCase().includes(q))

  return (
    <nav aria-label="Pages" className="scroll-thin flex w-[248px] shrink-0 flex-col overflow-y-auto border-r border-line px-3 pb-6 pt-6">
      <div className="mb-3 flex items-center justify-between px-1.5">
        <h1 className="text-[22px] font-medium tracking-[-0.025em] text-ink">Docs</h1>
        <span className="flex">
          <IconButton icon={ClipboardPasteIcon} label="Paste markdown" onClick={onPaste} />
          <IconButton icon={PlusSignIcon} label="New page" onClick={onNew} />
        </span>
      </div>
      <p className="mb-3 px-1.5 text-[12.5px] leading-relaxed text-muted">Ideas and notes your team writes together.</p>
      <SearchInput value={query} onChange={setQuery} placeholder="Search pages" className="mb-4" />

      {folders.map((folder) => {
        const items = shown.filter((d) => d.folderId === folder.id)
        if (!items.length) return null
        return (
          <div key={folder.id} className="mb-4">
            <div className="eyebrow mb-1.5 px-2.5">{folder.name}</div>
            {items.map((d) => (
              <button
                key={d.id}
                type="button"
                onClick={() => navigate(`/docs/${d.id}`)}
                className={cn(
                  'flex h-9 w-full items-center gap-2.5 rounded-[9px] px-2.5 text-left text-[13.5px] transition-colors',
                  d.id === activeId ? 'bg-pill font-medium text-ink' : 'text-ink-2 hover:bg-pill/60 hover:text-ink'
                )}
              >
                <Icon icon={d.conflictOf ? Alert02Icon : Note01Icon} size={16} className={d.conflictOf ? 'text-warn-ink' : ''} />
                <span className="flex-1 truncate">{d.title}</span>
                {pending[d.id] ? (
                  <span title="Waiting to sync">
                    <StatusDot tone="warn" />
                  </span>
                ) : (
                  d.presence.length > 0 && <StatusDot tone="ok" live />
                )}
              </button>
            ))}
          </div>
        )
      })}
      {shown.length === 0 && <EmptyState icon={Note01Icon} title="No pages found" className="!py-6" />}
    </nav>
  )
}

function Details({ doc }: { doc: DocItem }) {
  const folder = useWorkspaceStore((s) => s.folders.find((f) => f.id === doc.folderId))
  const { openAssignModal, showToast } = useWorkspaceStore()
  const { online, pending, lastSynced, setOnline } = useDocsStore()
  const headings = headingsOf(doc.content)
  const path = `~/AgentDrop/${folder?.name ?? 'Docs'}/${doc.title}.md`
  const waiting = pending[doc.id]?.changes ?? 0

  const exportMarkdown = () => {
    const url = URL.createObjectURL(new Blob([doc.content], { type: 'text/markdown' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `${doc.title}.md`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`Exported ${doc.title}.md`)
  }

  return (
    <aside className="animate-fade scroll-thin w-[288px] shrink-0 space-y-6 overflow-y-auto border-l border-line bg-white/50 p-5">
      <Card padded={false} className="p-4">
        <div className="flex items-center justify-between">
          <span className="text-[13.5px] font-medium text-ink">Work offline</span>
          <Switch size="sm" label="Work offline" checked={!online} onChange={(offline) => setOnline(!offline)} />
        </div>
        <p className="mt-1.5 text-[12px] leading-relaxed text-muted">
          {online
            ? `Synced ${lastSynced}. Changes appear for others as you type.`
            : waiting
              ? `${waiting} ${waiting === 1 ? 'change' : 'changes'} on this page will send when you reconnect.`
              : 'Edits are saved on this device and sent when you reconnect.'}
        </p>
      </Card>

      <section>
        <div className="eyebrow mb-2.5">Here now</div>
        {doc.presence.length === 0 && <p className="text-[12.5px] text-muted">Only you.</p>}
        <ul className="space-y-2.5">
          {doc.presence.map((p) => (
            <li key={p.id} className="flex items-center gap-2.5">
              <ActorAvatar name={p.name} type={p.type} size={28} />
              <span className="min-w-0">
                <span className="block truncate text-[13px] font-medium text-ink">{p.name}</span>
                <span className="block truncate text-[12px] text-muted">{p.activity}</span>
              </span>
            </li>
          ))}
        </ul>
      </section>

      {headings.length > 1 && (
        <section>
          <div className="eyebrow mb-2">On this page</div>
          <ul>
            {headings.map((h) => (
              <li key={`${h.block}-${h.text}`}>
                <button
                  type="button"
                  onClick={() => document.getElementById(`block-${h.block}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })}
                  className="w-full truncate rounded-[7px] py-1 pr-2 text-left text-[12.5px] text-ink-2 hover:bg-pill/60 hover:text-ink"
                  style={{ paddingLeft: 8 + (h.level - 1) * 10 }}
                >
                  {h.text}
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section>
        <div className="eyebrow mb-2.5">History</div>
        <ol className="space-y-3">
          {doc.history.slice(0, 4).map((h) => (
            <li key={h.id} className="flex gap-2.5">
              <ActorAvatar name={h.who} type={h.type} size={22} />
              <span className="min-w-0">
                <span className="block text-[12.5px] leading-snug text-ink">{h.note}</span>
                <span className="block text-[11.5px] text-muted">
                  {h.who} · {h.time}
                </span>
              </span>
            </li>
          ))}
        </ol>
      </section>

      <section>
        <div className="eyebrow mb-2">Also a file</div>
        <button
          type="button"
          onClick={() => {
            navigator.clipboard?.writeText(path).then(
              () => showToast('Path copied'),
              () => showToast('Could not copy')
            )
          }}
          className="flex w-full items-center gap-2 rounded-[10px] bg-card px-3 py-2.5 text-left ring-1 ring-inset ring-line hover:bg-card-hover"
        >
          <span className="min-w-0 flex-1 truncate font-mono text-[11.5px] text-ink-2">{path}</span>
          <Icon icon={Copy01Icon} size={14} className="text-muted" />
        </button>
        <p className="mt-1.5 text-[12px] text-muted">Agents read and edit the same markdown file.</p>
      </section>

      <div className="grid grid-cols-2 gap-2">
        <Button variant="secondary" size="sm" icon={Download04Icon} onClick={exportMarkdown}>
          Export
        </Button>
        <Button
          variant="primary"
          size="sm"
          icon={UserAdd01Icon}
          onClick={() => openAssignModal({ fileName: `${doc.title}.md`, folderPath: folder?.name ?? '', folderId: doc.folderId, kind: 'markdown' })}
        >
          Assign
        </Button>
      </div>
    </aside>
  )
}

export function DocsPage() {
  const { docId } = useParams()
  const navigate = useNavigate()
  const docs = useDocsStore((s) => s.docs)
  const { editDoc, createDoc, appendToDoc, online } = useDocsStore()
  const folders = useWorkspaceStore((s) => s.folders)
  const [mode, setMode] = useState<'page' | 'markdown'>('page')
  const [pasteOpen, setPasteOpen] = useState(false)
  const [showDetails, setShowDetails] = useState(() => window.innerWidth >= 1280)

  const doc = docs.find((d) => d.id === docId) ?? docs[0]
  const folder = folders.find((f) => f.id === doc?.folderId)
  const id = doc?.id

  // Pasting anywhere outside a text field adds the markdown to the open page.
  useEffect(() => {
    if (!id || pasteOpen) return
    const onPaste = (e: ClipboardEvent) => {
      const el = e.target as HTMLElement
      if (el.closest('input, textarea, [contenteditable="true"], [role="dialog"]')) return
      const text = e.clipboardData?.getData('text/plain')
      if (!text?.trim()) return
      e.preventDefault()
      appendToDoc(id, text)
    }
    window.addEventListener('paste', onPaste)
    return () => window.removeEventListener('paste', onPaste)
  }, [id, pasteOpen, appendToDoc])

  const newPage = () => navigate(`/docs/${createDoc(doc?.folderId ?? 'marketing')}`)

  return (
    <div className="flex h-full min-h-0">
      <DocList activeId={doc?.id} onNew={newPage} onPaste={() => setPasteOpen(true)} />

      {doc ? (
        <div className="flex min-w-0 flex-1 flex-col">
          <div className="flex h-14 shrink-0 items-center gap-3 border-b border-line px-6">
            <span className="min-w-0 flex-1 truncate text-[13px] text-muted">
              {folder?.name} / <span className="text-ink-2">{doc.title}</span>
            </span>
            {doc.presence.length > 0 && <AvatarStack people={doc.presence} size={26} />}
            <SyncChip />
            <Segmented
              size="sm"
              value={mode}
              onChange={setMode}
              options={[
                { value: 'page', label: 'Page' },
                { value: 'markdown', label: 'Markdown' },
              ]}
            />
            <IconButton icon={SidebarRightIcon} label={showDetails ? 'Hide details' : 'Show details'} active={showDetails} onClick={() => setShowDetails((v) => !v)} />
          </div>

          <div className="scroll-thin min-h-0 flex-1 overflow-y-auto">
            <article className="mx-auto w-full max-w-[760px] px-10 pb-24 pt-8">
              {doc.conflictOf && (
                <Callout
                  tone="warn"
                  className="mb-5"
                  title="Both sides changed this page"
                  action={
                    <Button size="xs" variant="secondary" onClick={() => navigate(`/docs/${doc.conflictOf}`)}>
                      Open the shared page
                    </Button>
                  }
                >
                  This is your offline version, kept so nothing is lost. Copy what you need into the shared page.
                </Callout>
              )}

              <input
                value={doc.title}
                aria-label="Page title"
                onChange={(e) => editDoc(doc.id, { title: e.target.value })}
                className="mb-1 w-full bg-transparent text-[13px] font-medium text-ink-2 placeholder:text-faint focus:outline-none"
                placeholder="Untitled"
              />
              <div className="mb-6 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-muted">
                <span>
                  Edited by {doc.updatedBy} · {doc.updatedAt}
                </span>
                <span>{wordCount(doc.content)} words</span>
                <span className="flex items-center gap-1">
                  <Icon icon={LockIcon} size={12} /> Encrypted
                </span>
              </div>

              {mode === 'page' ? (
                <BlockEditor key={doc.id} content={doc.content} onChange={(content) => editDoc(doc.id, { content })} />
              ) : (
                <textarea
                  value={doc.content}
                  aria-label="Markdown source"
                  spellCheck={false}
                  onChange={(e) => editDoc(doc.id, { content: e.target.value })}
                  className="scroll-thin min-h-[60vh] w-full resize-y rounded-[14px] bg-white p-5 font-mono text-[13px] leading-[1.7] text-ink ring-1 ring-line focus:outline-none focus:ring-2 focus:ring-brand-400"
                />
              )}

              <div className="mt-8 flex items-center gap-2 text-[12px] text-muted">
                <Icon icon={online ? Wifi01Icon : WifiDisconnected01Icon} size={14} />
                {online ? 'Demo sync: open this page in a second tab to watch changes arrive live.' : 'Offline: changes stay on this tab until you go online.'}
              </div>
            </article>
          </div>
        </div>
      ) : (
        <div className="flex-1">
          <EmptyState icon={Note01Icon} title="No pages yet" body="Create a page or paste markdown to start." action={<Button variant="primary" onClick={newPage}>New page</Button>} />
        </div>
      )}

      {doc && showDetails && <Details doc={doc} />}

      {pasteOpen && <PasteMarkdownModal currentDoc={doc} onClose={() => setPasteOpen(false)} onCreated={(newId) => navigate(`/docs/${newId}`)} />}
    </div>
  )
}
