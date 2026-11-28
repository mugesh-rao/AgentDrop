import {
  Delete02Icon,
  Download04Icon,
  EyeIcon,
  GitMergeIcon,
  Key01Icon,
  Share08Icon,
  ShieldKeyIcon,
  TaskDone01Icon,
  Edit02Icon,
} from '@hugeicons/core-free-icons'
import type { IconSvgElement } from '@hugeicons/react'
import { useState } from 'react'
import { Page, PageHeader } from '../components/layout/Page'
import { ActorAvatar, Badge, Button, Callout, EmptyState, Icon, SearchInput, Segmented, type BadgeTone } from '../components/ui'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import type { AuditEvent } from '../types/workspace'

const ACTION_META: Record<AuditEvent['action'], { label: string; icon: IconSvgElement; tone: BadgeTone }> = {
  read: { label: 'Read', icon: EyeIcon, tone: 'neutral' },
  write: { label: 'Write', icon: Edit02Icon, tone: 'brand' },
  merge: { label: 'Merge', icon: GitMergeIcon, tone: 'ok' },
  assign: { label: 'Assign', icon: TaskDone01Icon, tone: 'lav' },
  token: { label: 'Token', icon: Key01Icon, tone: 'neutral' },
  blocked: { label: 'Blocked', icon: ShieldKeyIcon, tone: 'bad' },
  delete: { label: 'Delete', icon: Delete02Icon, tone: 'warn' },
  share: { label: 'Share', icon: Share08Icon, tone: 'brand' },
}

export function AuditLogPage() {
  const { audit, showToast } = useWorkspaceStore()
  const [who, setWho] = useState<'all' | 'human' | 'agent'>('all')
  const [query, setQuery] = useState('')
  const [onlyBlocked, setOnlyBlocked] = useState(false)

  const rows = audit.filter(
    (e) =>
      (who === 'all' || e.actorType === who) &&
      (!onlyBlocked || e.action === 'blocked') &&
      (!query || `${e.actorName} ${e.path} ${e.detail}`.toLowerCase().includes(query.toLowerCase()))
  )
  const blocked = audit.filter((e) => e.action === 'blocked').length

  return (
    <Page wide>
      <PageHeader
        title="Audit log"
        subtitle="Every read, write, merge and token, by people and agents. Entries can’t be edited or deleted."
        actions={
          <Button variant="secondary" icon={Download04Icon} onClick={() => showToast('Exported audit log as CSV')}>
            Export CSV
          </Button>
        }
      />

      {blocked > 0 && (
        <Callout
          tone="bad"
          className="mb-5"
          title={`${blocked} secret leak blocked today`}
          action={
            <Button size="xs" variant="secondary" onClick={() => setOnlyBlocked((v) => !v)}>
              {onlyBlocked ? 'Show all' : 'Show'}
            </Button>
          }
        >
          The scanner stopped API keys from leaving a device. Nothing was synced.
        </Callout>
      )}

      <div className="mb-4 flex items-center gap-3">
        <Segmented
          value={who}
          onChange={setWho}
          options={[
            { value: 'all', label: 'Everyone', count: audit.length },
            { value: 'human', label: 'People' },
            { value: 'agent', label: 'Agents' },
          ]}
        />
        <SearchInput value={query} onChange={setQuery} placeholder="Filter by name, path or detail" className="w-[300px]" />
      </div>

      <div className="overflow-hidden rounded-[14px] bg-white ring-1 ring-line">
        <div className="grid grid-cols-[90px_minmax(0,1.3fr)_110px_minmax(0,2fr)_minmax(0,1.6fr)_130px] gap-3 border-b border-line bg-card px-4 py-2.5 text-[12px] font-medium text-muted">
          <span>Time</span>
          <span>Who</span>
          <span>Action</span>
          <span>Path</span>
          <span>Detail</span>
          <span>Version</span>
        </div>
        {rows.map((e) => {
          const m = ACTION_META[e.action]
          return (
            <div
              key={e.id}
              className="grid grid-cols-[90px_minmax(0,1.3fr)_110px_minmax(0,2fr)_minmax(0,1.6fr)_130px] items-center gap-3 border-b border-line px-4 py-2.5 text-[13px] last:border-0 hover:bg-panel"
            >
              <span className="font-mono text-[12px] tabular-nums text-muted">{e.timestamp}</span>
              <span className="flex min-w-0 items-center gap-2">
                <ActorAvatar name={e.actorName} type={e.actorType} size={24} />
                <span className="truncate text-ink">{e.actorName}</span>
              </span>
              <span>
                <Badge tone={m.tone} icon={m.icon}>
                  {m.label}
                </Badge>
              </span>
              <span className="truncate font-mono text-[12px] text-ink-2" title={e.path}>
                {e.path}
              </span>
              <span className="truncate text-ink-2" title={e.detail}>
                {e.detail}
              </span>
              <span className="font-mono text-[11.5px] text-muted">{e.versionHash}</span>
            </div>
          )
        })}
        {rows.length === 0 && <EmptyState icon={ShieldKeyIcon} title="No entries match" />}
      </div>

      <div className="mt-4 flex items-center gap-2 text-[12px] text-muted">
        <Icon icon={ShieldKeyIcon} size={14} />
        Each entry is signed and chained, so any change would be detected.
      </div>
    </Page>
  )
}
