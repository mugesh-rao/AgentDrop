import { Cancel01Icon, Tick02Icon } from '@hugeicons/core-free-icons'
import { useMemo, useState } from 'react'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import type { AssignmentStatus } from '../../types/workspace'
import { AgentAvatar, Avatar, Badge, Button, Icon, Input, Segmented, Textarea } from '../ui'

interface Candidate {
  id: string
  type: 'agent' | 'human'
  name: string
  sub: string
  handle: string
  online?: boolean
}

/** Mention-style picker for teammates and agents, status, and an instruction note. */
export function AssignForm({
  defaultNote = '',
  submitLabel = 'Assign',
  onSubmit,
  onCancel,
}: {
  defaultNote?: string
  submitLabel?: string
  onSubmit: (assigneeId: string, note: string, status: AssignmentStatus) => void
  onCancel?: () => void
}) {
  const agents = useWorkspaceStore((s) => s.agents)
  const teammates = useWorkspaceStore((s) => s.teammates)
  const [query, setQuery] = useState('')
  const [focused, setFocused] = useState(false)
  const [selected, setSelected] = useState<Candidate | null>(null)
  const [filter, setFilter] = useState<'all' | 'agent' | 'human'>('all')
  const [status, setStatus] = useState<AssignmentStatus>('Needs review')
  const [note, setNote] = useState(defaultNote)

  const candidates: Candidate[] = useMemo(
    () => [
      ...agents.map((a) => ({
        id: a.id,
        type: 'agent' as const,
        name: a.name,
        handle: a.handle,
        sub: `AI agent · ${a.tool}`,
      })),
      ...teammates.map((t) => ({
        id: t.id,
        type: 'human' as const,
        name: t.name,
        handle: '@' + t.name.split(' ')[0].toLowerCase(),
        sub: t.role,
        online: t.online,
      })),
    ],
    [agents, teammates]
  )

  const q = query.replace(/^@/, '').toLowerCase()
  const matches = candidates.filter(
    (c) =>
      (filter === 'all' || c.type === filter) &&
      (!q || c.name.toLowerCase().includes(q) || c.handle.toLowerCase().includes(q))
  )
  const showList = !selected && (focused || query.length > 0)

  return (
    <div className="space-y-4">
      <div>
        <div className="mb-1.5 flex items-center justify-between">
          <span className="text-[13px] font-medium text-ink">Assign to</span>
          <Segmented
            size="sm"
            value={filter}
            onChange={setFilter}
            options={[
              { value: 'all', label: 'All' },
              { value: 'agent', label: 'Agents' },
              { value: 'human', label: 'People' },
            ]}
          />
        </div>
        {selected ? (
          <div className="flex h-11 items-center gap-2.5 rounded-[10px] bg-white px-2.5 ring-1 ring-inset ring-brand-300">
            {selected.type === 'agent' ? <AgentAvatar size={26} /> : <Avatar name={selected.name} size={26} />}
            <span className="flex-1 text-[13.5px]">
              <span className="font-medium text-ink">{selected.handle}</span>
              <span className="text-muted"> · {selected.sub}</span>
            </span>
            <button
              type="button"
              aria-label="Clear assignee"
              onClick={() => setSelected(null)}
              className="grid h-7 w-7 place-items-center rounded-md text-muted hover:bg-pill"
            >
              <Icon icon={Cancel01Icon} size={14} />
            </button>
          </div>
        ) : (
          <div className="relative">
            <Input
              value={query}
              placeholder="Type @ to find a teammate or agent"
              onChange={(e) => setQuery(e.target.value)}
              onFocus={() => setFocused(true)}
              onBlur={() => window.setTimeout(() => setFocused(false), 150)}
              className="h-11"
            />
            {showList && (
              <div className="animate-pop absolute inset-x-0 top-[calc(100%+6px)] z-20 max-h-[244px] overflow-y-auto rounded-[12px] bg-white py-1.5 shadow-pop">
                {matches.length === 0 && <div className="px-4 py-3 text-[13px] text-muted">No one matches “{query}”.</div>}
                {matches.map((c, i) => (
                  <button
                    key={c.id}
                    type="button"
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => {
                      setSelected(c)
                      setQuery('')
                    }}
                    className={cn(
                      'flex w-full items-center gap-3 px-3 py-2 text-left hover:bg-brand-50',
                      i === 0 && q && 'bg-brand-50'
                    )}
                  >
                    {c.type === 'agent' ? <AgentAvatar size={28} /> : <Avatar name={c.name} size={28} online={c.online} />}
                    <span className="min-w-0 flex-1">
                      <span className="block text-[13.5px] font-medium text-ink">{c.handle}</span>
                      <span className="block truncate text-[12px] text-muted">
                        {c.name} · {c.sub}
                      </span>
                    </span>
                    {c.type === 'agent' && <Badge tone="brand">Agent</Badge>}
                  </button>
                ))}
              </div>
            )}
          </div>
        )}
      </div>

      <div>
        <span className="mb-1.5 block text-[13px] font-medium text-ink">Status</span>
        <div className="grid grid-cols-3 gap-1 rounded-[10px] bg-pill p-[3px]">
          {(['Needs review', 'In progress', 'Approved'] as AssignmentStatus[]).map((s) => (
            <button
              key={s}
              type="button"
              onClick={() => setStatus(s)}
              className={cn(
                'flex h-8 items-center justify-center gap-1.5 rounded-[8px] text-[13px] font-medium transition-all',
                status === s ? 'bg-ink text-white' : 'text-ink-2 hover:text-ink'
              )}
            >
              {status === s && <Icon icon={Tick02Icon} size={13} />}
              {s}
            </button>
          ))}
        </div>
      </div>

      <div>
        <span className="mb-1.5 block text-[13px] font-medium text-ink">
          Instructions <span className="font-normal text-muted">(optional)</span>
        </span>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} placeholder="What should they do with this file?" />
        <div className="mt-1.5 text-[12px] text-muted">The note travels with the file, so the next person or agent knows why it was sent.</div>
      </div>

      <div className="flex justify-end gap-2 pt-1">
        {onCancel && (
          <Button variant="secondary" onClick={onCancel}>
            Cancel
          </Button>
        )}
        <Button variant="primary" disabled={!selected} onClick={() => selected && onSubmit(selected.id, note, status)}>
          {submitLabel}
        </Button>
      </div>
    </div>
  )
}
