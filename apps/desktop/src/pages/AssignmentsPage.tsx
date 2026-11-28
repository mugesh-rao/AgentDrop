import {
  Alert02Icon,
  ArrowReloadHorizontalIcon,
  Calendar03Icon,
  Cancel01Icon,
  CheckmarkCircle02Icon,
  FolderOpenIcon,
  PlusSignIcon,
  TaskDone01Icon,
  Tick02Icon,
} from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { PageHeader } from '../components/layout/Page'
import {
  AgentAvatar,
  Avatar,
  Badge,
  Button,
  Callout,
  EmptyState,
  FileIcon,
  Icon,
  IconButton,
  SearchInput,
  Segmented,
  type BadgeTone,
} from '../components/ui'
import { cn } from '../lib/cn'
import { ASSIGNMENT_STATUS_TONE } from '../lib/tokens'
import { useAssignee, useWorkspaceStore } from '../store/useWorkspaceStore'
import type { AssignmentItem, AssignmentStatus } from '../types/workspace'

const COLUMNS: Array<{ status: AssignmentStatus; tone: BadgeTone; hint: string }> = [
  { status: 'Needs review', tone: ASSIGNMENT_STATUS_TONE['Needs review'], hint: 'Waiting for a person to check' },
  { status: 'In progress', tone: ASSIGNMENT_STATUS_TONE['In progress'], hint: 'Someone is working on it' },
  { status: 'Approved', tone: ASSIGNMENT_STATUS_TONE.Approved, hint: 'Done and signed off' },
]

function AssigneeLine({ id }: { id: string }) {
  const who = useAssignee(id)
  if (!who) return null
  return (
    <span className="flex min-w-0 items-center gap-1.5 text-[12.5px] text-ink-2">
      {who.type === 'agent' ? <AgentAvatar size={20} /> : <Avatar name={who.name} size={20} />}
      <span className="truncate">{who.type === 'agent' ? who.handle : who.name}</span>
    </span>
  )
}

function AssignmentCard({ a, selected, onSelect }: { a: AssignmentItem; selected: boolean; onSelect: () => void }) {
  return (
    <button
      type="button"
      onClick={onSelect}
      className={cn(
        'w-full rounded-[13px] bg-white p-4 text-left ring-1 transition-all',
        selected ? 'ring-2 ring-brand-400' : 'ring-line hover:ring-line-strong hover:shadow-soft'
      )}
    >
      <div className="flex items-start gap-3">
        <FileIcon kind={a.kind} size={34} />
        <div className="min-w-0 flex-1">
          <div className="truncate text-[14px] font-medium text-ink">{a.fileName}</div>
          <div className="truncate text-[12px] text-muted">{a.folderPath}</div>
        </div>
      </div>
      <p className="mt-3 line-clamp-2 text-[13px] leading-relaxed text-ink-2">{a.instructions}</p>
      {a.sourceChangedWarning && (
        <div className="mt-3 flex items-center gap-1.5 rounded-[8px] bg-warn-bg px-2.5 py-1.5 text-[12px] font-medium text-warn-ink">
          <Icon icon={Alert02Icon} size={13} /> Source changed
        </div>
      )}
      <div className="mt-3.5 flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
        <AssigneeLine id={a.assignedToId} />
        {a.due && (
          <span className="flex shrink-0 items-center gap-1 text-[11.5px] text-muted">
            <Icon icon={Calendar03Icon} size={12} /> {a.due}
          </span>
        )}
      </div>
    </button>
  )
}

function AssignmentDetail({ a, onClose }: { a: AssignmentItem; onClose: () => void }) {
  const navigate = useNavigate()
  const { updateAssignmentStatus, requestAssignmentUpdate } = useWorkspaceStore()
  const who = useAssignee(a.assignedToId)
  const col = COLUMNS.find((c) => c.status === a.status)!

  return (
    <div className="p-6">
      <div className="flex items-start gap-3.5">
        <FileIcon kind={a.kind} size={48} />
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-[18px] font-medium tracking-[-0.02em] text-ink">{a.fileName}</h2>
          <div className="mt-1.5 flex items-center gap-2">
            <Badge tone={col.tone}>{a.status}</Badge>
            <span className="text-[12px] text-muted">{a.updatedAt}</span>
          </div>
        </div>
        <IconButton icon={Cancel01Icon} label="Close" onClick={onClose} />
      </div>

      <div className="mt-6 space-y-5">
        <div className="grid grid-cols-2 gap-3">
          <div className="rounded-[12px] bg-card p-3 ring-1 ring-inset ring-line">
            <div className="eyebrow mb-2">Assigned to</div>
            <div className="flex items-center gap-2">
              {who?.type === 'agent' ? <AgentAvatar size={26} /> : <Avatar name={who?.name ?? '?'} size={26} />}
              <span className="truncate text-[13.5px] font-medium text-ink">{who?.name}</span>
            </div>
          </div>
          <div className="rounded-[12px] bg-card p-3 ring-1 ring-inset ring-line">
            <div className="eyebrow mb-2">Assigned by</div>
            <div className="flex items-center gap-2">
              <Avatar name={a.assignedBy} size={26} />
              <span className="truncate text-[13.5px] font-medium text-ink">{a.assignedBy}</span>
            </div>
          </div>
        </div>

        <div>
          <div className="eyebrow mb-2">Instructions</div>
          <p className="rounded-[12px] bg-white p-3.5 text-[13.5px] leading-relaxed text-ink ring-1 ring-line">{a.instructions}</p>
        </div>

        {a.sourceChangedWarning && (
          <Callout tone="warn" title="This was built from an outdated file">
            {a.sourceChangedWarning}
          </Callout>
        )}

        <div>
          <div className="eyebrow mb-2">Progress</div>
          <ol className="space-y-2.5">
            {COLUMNS.map((c, i) => {
              const reached = COLUMNS.findIndex((x) => x.status === a.status) >= i
              return (
                <li key={c.status} className="flex items-center gap-3 text-[13px]">
                  <span className={cn('grid h-6 w-6 place-items-center rounded-full', reached ? 'bg-ink text-white' : 'bg-pill text-faint')}>
                    <Icon icon={reached ? Tick02Icon : TaskDone01Icon} size={13} />
                  </span>
                  <span className={reached ? 'font-medium text-ink' : 'text-muted'}>{c.status}</span>
                  <span className="text-[12px] text-faint">{c.hint}</span>
                </li>
              )
            })}
          </ol>
        </div>
      </div>

      <div className="mt-7 space-y-2">
        {a.sourceChangedWarning && (
          <Button block variant="secondary" icon={ArrowReloadHorizontalIcon} onClick={() => requestAssignmentUpdate(a.id)}>
            Ask to redo with the latest files
          </Button>
        )}
        <div className="grid grid-cols-2 gap-2">
          <Button variant="secondary" icon={FolderOpenIcon} onClick={() => navigate(`/files/${a.folderId}`)}>
            Open file
          </Button>
          {a.status === 'Approved' ? (
            <Button variant="secondary" onClick={() => updateAssignmentStatus(a.id, 'In progress')}>
              Reopen
            </Button>
          ) : a.status === 'Needs review' ? (
            <Button variant="primary" icon={CheckmarkCircle02Icon} onClick={() => updateAssignmentStatus(a.id, 'Approved')}>
              Approve
            </Button>
          ) : (
            <Button variant="primary" onClick={() => updateAssignmentStatus(a.id, 'Needs review')}>
              Ready for review
            </Button>
          )}
        </div>
        {a.status === 'Needs review' && (
          <Button block variant="ghost" onClick={() => updateAssignmentStatus(a.id, 'In progress')}>
            Request changes
          </Button>
        )}
      </div>
    </div>
  )
}

export function AssignmentsPage() {
  const [params] = useSearchParams()
  const { assignments, openAssignModal } = useWorkspaceStore()
  const [scope, setScope] = useState<'all' | 'agents' | 'people' | 'mine'>('all')
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(params.get('a'))

  const currentUserName = useWorkspaceStore((s) => s.currentUser.name)
  const visible = assignments.filter((a) => {
    if (query && !`${a.fileName} ${a.instructions}`.toLowerCase().includes(query.toLowerCase())) return false
    if (scope === 'agents') return a.assignedToId.startsWith('ag-') || a.assignedToId.startsWith('agt_')
    if (scope === 'people') return a.assignedToId.startsWith('tm-') || a.assignedToId.startsWith('usr_')
    if (scope === 'mine') return a.assignedBy === currentUserName
    return true
  })
  const selected = assignments.find((a) => a.id === selectedId)

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="Assignments"
          subtitle="Files handed to a teammate or an agent, with a note on what to do."
          actions={
            <Button variant="primary" icon={PlusSignIcon} onClick={() => openAssignModal({ fileName: 'Campaign brief.md', folderPath: 'Marketing', fileId: 'file-campaign-brief', folderId: 'marketing', kind: 'markdown' })}>
              New assignment
            </Button>
          }
        />
        <div className="mb-5 flex items-center gap-3">
          <Segmented
            value={scope}
            onChange={setScope}
            options={[
              { value: 'all', label: 'All', count: assignments.length },
              { value: 'agents', label: 'To agents' },
              { value: 'people', label: 'To people' },
              { value: 'mine', label: 'Sent by me' },
            ]}
          />
          <SearchInput value={query} onChange={setQuery} placeholder="Search assignments" className="w-[240px]" />
        </div>

        <div className="grid grid-cols-3 gap-3 2xl:gap-4">
          {COLUMNS.map((c) => {
            const items = visible.filter((a) => a.status === c.status)
            return (
              <div key={c.status} className="flex min-h-[420px] flex-col rounded-[16px] bg-card p-3 ring-1 ring-inset ring-line">
                <div className="mb-3 flex items-center justify-between px-1.5 pt-1">
                  <div className="flex items-center gap-2">
                    <Badge tone={c.tone} dot>
                      {c.status}
                    </Badge>
                    <span className="text-[12.5px] tabular-nums text-muted">{items.length}</span>
                  </div>
                </div>
                <div className="space-y-2.5">
                  {items.map((a) => (
                    <AssignmentCard key={a.id} a={a} selected={a.id === selectedId} onSelect={() => setSelectedId(a.id)} />
                  ))}
                </div>
                {items.length === 0 && <EmptyState icon={TaskDone01Icon} title="Nothing here" body={c.hint} className="py-8" />}
              </div>
            )
          })}
        </div>
      </div>

      {selected && (
        <aside className="animate-fade scroll-thin w-[360px] 2xl:w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <AssignmentDetail key={selected.id} a={selected} onClose={() => setSelectedId(null)} />
        </aside>
      )}
    </div>
  )
}
