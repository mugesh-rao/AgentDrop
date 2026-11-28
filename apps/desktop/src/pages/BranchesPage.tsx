import {
  Alert02Icon,
  ArrowReloadHorizontalIcon,
  CheckmarkCircle02Icon,
  Delete02Icon,
  GitBranchIcon,
  GitMergeIcon,
  InformationCircleIcon,
} from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { PageHeader } from '../components/layout/Page'
import {
  AgentAvatar,
  Badge,
  Button,
  Callout,
  Card,
  EmptyState,
  Icon,
  ProgressBar,
  Segmented,
  StatusDot,
} from '../components/ui'
import { cn } from '../lib/cn'
import { BRANCH_STATUS_TONE } from '../lib/tokens'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import type { BranchItem } from '../types/workspace'

const CHANGE_STYLE = {
  added: { label: 'A', cls: 'bg-ok-bg text-ok-ink' },
  modified: { label: 'M', cls: 'bg-brand-100 text-brand-800' },
  deleted: { label: 'D', cls: 'bg-bad-bg text-bad-ink' },
}

function BranchRow({ b, selected, onSelect }: { b: BranchItem; selected: boolean; onSelect: () => void }) {
  const agent = useWorkspaceStore((s) => s.agents.find((a) => a.id === b.agentId))
  const adds = b.changes.reduce((n, c) => n + c.additions, 0)
  const dels = b.changes.reduce((n, c) => n + c.deletions, 0)
  return (
    <button
      type="button"
      onClick={onSelect}
      className={cn(
        'flex w-full items-center gap-4 rounded-[13px] px-4 py-3.5 text-left transition-colors',
        selected ? 'bg-card ring-1 ring-inset ring-line-strong' : 'hover:bg-card/70'
      )}
    >
      <AgentAvatar size={36} working={b.status === 'Running'} />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <Icon icon={GitBranchIcon} size={14} className="text-muted" />
          <span className="font-mono text-[13px] font-medium text-ink">{b.name}</span>
          <span className="text-[12.5px] text-muted">· {agent?.handle}</span>
        </div>
        <div className="mt-0.5 truncate text-[13px] text-ink-2">{b.task}</div>
      </div>
      <div className="flex shrink-0 items-center gap-3">
        {b.staleWarning && <Icon icon={Alert02Icon} size={16} className="text-warn-ink" />}
        <span className="font-mono text-[12px] tabular-nums">
          <span className="text-ok-ink">+{adds}</span> <span className="text-bad-ink">−{dels}</span>
        </span>
        <Badge tone={BRANCH_STATUS_TONE[b.status]} dot={b.status === 'Running'}>
          {b.status}
        </Badge>
      </div>
    </button>
  )
}

function BranchReview({ b }: { b: BranchItem }) {
  const { agents, mergeBranch, discardBranch, rebaseBranch, settings } = useWorkspaceStore()
  const agent = agents.find((a) => a.id === b.agentId)
  const closed = b.status === 'Merged' || b.status === 'Discarded'
  const writeLimit = 500

  return (
    <div className="space-y-4 p-6">
      <div className="flex items-start gap-3.5">
        <AgentAvatar size={48} working={b.status === 'Running'} />
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h2 className="font-mono text-[18px] font-medium text-ink">{b.name}</h2>
            <Badge tone={BRANCH_STATUS_TONE[b.status]}>{b.status}</Badge>
          </div>
          <p className="mt-1 text-[13px] text-ink-2">{b.task}</p>
          <p className="mt-0.5 text-[12px] text-muted">
            {agent?.name} · started {b.createdAt} · from {b.baseFolder}
          </p>
        </div>
      </div>

      <Callout tone="info">
        The agent worked on its own copy. Nothing reaches the shared folder until you merge.
      </Callout>

      {b.staleWarning && (
        <Callout
          tone="warn"
          title="Built on old files"
          action={
            <Button size="xs" variant="secondary" icon={ArrowReloadHorizontalIcon} onClick={() => rebaseBranch(b.id)}>
              Re-run on latest
            </Button>
          }
        >
          {b.staleWarning}
        </Callout>
      )}
      {b.conflictWith && (
        <Callout
          tone="bad"
          title="Overlapping edit"
          action={
            <Button size="xs" variant="secondary" onClick={() => rebaseBranch(b.id)}>
              Keep both
            </Button>
          }
        >
          {b.conflictWith} A copy named “.conflict.finance-agent” will be kept so nothing is lost.
        </Callout>
      )}

      {b.status === 'Running' && (
        <Card>
          <div className="mb-2 flex items-center justify-between text-[13px]">
            <span className="flex items-center gap-2 font-medium text-ink">
              <StatusDot tone="brand" live /> Writing files
            </span>
            <span className="tabular-nums text-muted">
              {b.writtenMB} / {writeLimit} MB limit
            </span>
          </div>
          <ProgressBar value={(b.writtenMB / writeLimit) * 100} tone={b.writtenMB / writeLimit > 0.5 ? 'warn' : 'brand'} />
          <p className="mt-2 text-[12px] text-muted">
            {settings.circuitBreaker ? 'The circuit breaker pauses this branch if it passes the limit.' : 'Circuit breaker is off in Settings.'}
          </p>
        </Card>
      )}

      <Card padded={false} tone="white">
        <div className="flex items-center justify-between border-b border-line px-4 py-3">
          <span className="text-[14px] font-medium text-ink">{b.changes.length} files changed</span>
          <span className="eyebrow">Diff preview</span>
        </div>
        <ul>
          {b.changes.map((c) => (
            <li key={c.path} className="flex items-center gap-3 border-b border-line px-4 py-2.5 text-[13px] last:border-0">
              <span className={cn('grid h-5 w-5 place-items-center rounded-[5px] font-mono text-[11px] font-semibold', CHANGE_STYLE[c.change].cls)}>
                {CHANGE_STYLE[c.change].label}
              </span>
              <span className="flex-1 truncate font-mono text-[12.5px] text-ink">{c.path}</span>
              <span className="font-mono text-[12px]">
                <span className="text-ok-ink">+{c.additions}</span> <span className="text-bad-ink">−{c.deletions}</span>
              </span>
            </li>
          ))}
        </ul>
      </Card>

      <div className="overflow-hidden rounded-[14px] bg-white ring-1 ring-line">
        <div className="border-b border-line bg-card px-4 py-2.5 font-mono text-[12px] text-ink-2">{b.preview.path}</div>
        <div className="py-2 font-mono text-[12.5px] leading-[1.7]">
          {b.preview.lines.map((l, i) => (
            <div
              key={i}
              className={cn(
                'flex gap-3 px-4',
                l.type === 'add' && 'bg-ok-bg/70 text-ok-ink',
                l.type === 'remove' && 'bg-bad-bg/70 text-bad-ink',
                l.type === 'context' && 'text-ink-2'
              )}
            >
              <span className="w-3 select-none text-faint">{l.type === 'add' ? '+' : l.type === 'remove' ? '−' : ''}</span>
              <span className="whitespace-pre-wrap">{l.text || ' '}</span>
            </div>
          ))}
        </div>
      </div>

      {!closed && (
        <div className="sticky bottom-0 -mx-6 flex gap-2 border-t border-line bg-white/90 px-6 py-4 backdrop-blur">
          <Button variant="danger" icon={Delete02Icon} onClick={() => discardBranch(b.id)}>
            Discard
          </Button>
          <div className="flex-1" />
          <Button
            variant="primary"
            icon={GitMergeIcon}
            disabled={b.status === 'Running' || !!b.conflictWith || !!b.staleWarning}
            onClick={() => mergeBranch(b.id)}
          >
            Approve & merge
          </Button>
        </div>
      )}
      {closed && (
        <Callout tone={b.status === 'Merged' ? 'ok' : 'info'}>
          {b.status === 'Merged' ? 'Merged into the shared folder. Everyone has the new version.' : 'Discarded. The shared folder was never touched.'}
        </Callout>
      )}
    </div>
  )
}

export function BranchesPage() {
  const [params] = useSearchParams()
  const branches = useWorkspaceStore((s) => s.branches)
  const [filter, setFilter] = useState<'open' | 'closed' | 'all'>('open')
  const [selectedId, setSelectedId] = useState<string | null>(params.get('b') ?? branches[0]?.id ?? null)

  const isOpen = (b: BranchItem) => b.status !== 'Merged' && b.status !== 'Discarded'
  const shown = branches.filter((b) => (filter === 'all' ? true : filter === 'open' ? isOpen(b) : !isOpen(b)))
  const selected = branches.find((b) => b.id === selectedId)
  const ready = branches.filter((b) => b.status === 'Ready for review').length

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="Branches"
          subtitle="Each agent works on its own safe copy. You review the changes, then merge or throw them away."
        />

        <div className="mb-5 grid grid-cols-3 gap-3">
          {[
            { label: 'Ready for review', value: ready, icon: CheckmarkCircle02Icon },
            { label: 'Running now', value: branches.filter((b) => b.status === 'Running').length, icon: GitBranchIcon },
            { label: 'Need attention', value: branches.filter((b) => b.status === 'Conflict' || b.staleWarning).length, icon: Alert02Icon },
          ].map((s) => (
            <div key={s.label} className="flex items-center gap-3 rounded-[12px] bg-card px-4 py-3.5 ring-1 ring-inset ring-line">
              <Icon icon={s.icon} size={20} className="text-ink-2" />
              <div>
                <div className="text-[22px] font-medium leading-none tabular-nums text-ink">{s.value}</div>
                <div className="eyebrow mt-1.5">{s.label}</div>
              </div>
            </div>
          ))}
        </div>

        <Segmented
          className="mb-3"
          value={filter}
          onChange={setFilter}
          options={[
            { value: 'open', label: 'Open', count: branches.filter(isOpen).length },
            { value: 'closed', label: 'Merged & discarded', count: branches.filter((b) => !isOpen(b)).length },
            { value: 'all', label: 'All' },
          ]}
        />

        <div className="space-y-1">
          {shown.map((b) => (
            <BranchRow key={b.id} b={b} selected={b.id === selected?.id} onSelect={() => setSelectedId(b.id)} />
          ))}
        </div>
        {shown.length === 0 && <EmptyState icon={GitBranchIcon} title="No branches here" body="When an agent starts a task, it gets its own branch automatically." />}

        <div className="mt-6 flex items-start gap-2.5 rounded-[12px] bg-card px-4 py-3 text-[12.5px] leading-relaxed text-muted ring-1 ring-inset ring-line">
          <Icon icon={InformationCircleIcon} size={16} className="mt-px shrink-0" />
          Branches are instant and use no extra disk space. Agents with “Branch only” access can never write to the shared folder directly.
        </div>
      </div>

      {selected && (
        <aside className="animate-fade scroll-thin w-[420px] 2xl:w-[480px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <BranchReview key={selected.id} b={selected} />
        </aside>
      )}
    </div>
  )
}
