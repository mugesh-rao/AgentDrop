import {
  Alert02Icon,
  Cancel01Icon,
  CheckmarkCircle02Icon,
  Download04Icon,
  FolderOpenIcon,
  PauseIcon,
  PlayIcon,
  PlusSignIcon,
  ShieldKeyIcon,
  Upload04Icon,
  UserAdd01Icon,
} from '@hugeicons/core-free-icons'
import { useMemo, useState } from 'react'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { AssignForm } from '../components/assign/AssignForm'
import { PageHeader } from '../components/layout/Page'
import {
  ActorAvatar,
  Badge,
  Button,
  Callout,
  Card,
  CardHeader,
  ChunkGrid,
  EmptyState,
  FileIcon,
  Icon,
  IconButton,
  ProgressBar,
  SearchInput,
  Segmented,
  StatusDot,
  Tabs,
  UsageBar,
} from '../components/ui'
import { cn } from '../lib/cn'
import { SOURCE_SWATCH } from '../lib/tokens'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import type { TransferItem } from '../types/workspace'

type Tab = 'incoming' | 'outgoing' | 'completed'

function isAgent(name: string) {
  return /agent|sandbox|codex|writer|reporter/i.test(name)
}

function DropRow({ t, selected, onSelect }: { t: TransferItem; selected: boolean; onSelect: () => void }) {
  const done = t.progress >= 100
  return (
    <button
      type="button"
      onClick={onSelect}
      className={cn(
        'flex w-full items-center gap-3.5 rounded-[12px] px-3.5 py-3 text-left transition-colors',
        selected ? 'bg-card ring-1 ring-inset ring-line-strong' : 'hover:bg-card/70'
      )}
    >
      <FileIcon kind={t.kind} size={40} />
      <div className="min-w-0 flex-1">
        <div className="truncate text-[14px] font-medium text-ink">{t.fileName}</div>
        <div className="mt-0.5 flex items-center gap-1.5 text-[12.5px] text-muted">
          <ActorAvatar name={t.from} type={isAgent(t.from) ? 'agent' : 'human'} size={16} />
          <span className="truncate">
            {t.from} · {t.size}
          </span>
        </div>
      </div>
      <div className="w-[108px] shrink-0 text-right">
        {done ? (
          <Badge tone="ok" icon={CheckmarkCircle02Icon}>
            Done
          </Badge>
        ) : (
          <>
            <div className="mb-1.5 flex justify-end gap-1.5 text-[12px] tabular-nums text-ink-2">
              {t.paused ? <span className="text-muted">Paused</span> : <span>{t.speed}</span>}
              <span className="font-medium text-ink">{t.progress}%</span>
            </div>
            <ProgressBar value={t.progress} paused={t.paused} />
          </>
        )}
      </div>
    </button>
  )
}

function ThroughputCard() {
  const [range, setRange] = useState<'today' | 'week'>('today')
  const transferChartToday = useWorkspaceStore((s) => s.transferChartToday)
  const transferChartWeek = useWorkspaceStore((s) => s.transferChartWeek)
  const data = range === 'today' ? transferChartToday : transferChartWeek
  return (
    <Card className="mt-4">
      <CardHeader
        title="Throughput · GB/s"
        size="md"
        action={
          <Segmented
            size="sm"
            value={range}
            onChange={setRange}
            options={[
              { value: 'today', label: 'Today' },
              { value: 'week', label: 'Week' },
            ]}
          />
        }
      />
      <div className="mt-3 h-[150px]">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 6, right: 4, left: 0, bottom: 0 }}>
            <defs>
              <linearGradient id="p2p" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="#0B5FFF" stopOpacity={0.22} />
                <stop offset="100%" stopColor="#0B5FFF" stopOpacity={0} />
              </linearGradient>
            </defs>
            <CartesianGrid vertical={false} stroke="#E6E2DA" />
            <XAxis dataKey="time" tickLine={false} axisLine={false} tick={{ fontSize: 11, fill: '#73716B' }} />
            <YAxis tickLine={false} axisLine={false} tick={{ fontSize: 11, fill: '#73716B' }} width={32} />
            <Tooltip
              contentStyle={{ borderRadius: 10, border: 'none', boxShadow: '0 8px 24px rgba(0,0,0,0.12)', fontSize: 12 }}
              formatter={(v, name) => [`${v} GB/s`, name === 'directP2P' ? 'Peer-to-peer' : 'Cloud fallback']}
            />
            <Area type="monotone" dataKey="directP2P" stroke="#0B5FFF" strokeWidth={2} fill="url(#p2p)" />
            <Area type="monotone" dataKey="cloudFallback" stroke="#A6C0FF" strokeWidth={2} fill="transparent" />
          </AreaChart>
        </ResponsiveContainer>
      </div>
      <div className="mt-2 flex gap-4 text-[11.5px] text-muted">
        <span className="flex items-center gap-1.5">
          <span className="h-2 w-2 rounded-full bg-brand-600" /> Peer-to-peer
        </span>
        <span className="flex items-center gap-1.5">
          <span className="h-2 w-2 rounded-full bg-brand-300" /> Cloud fallback
        </span>
      </div>
    </Card>
  )
}

function DropDetail({ t }: { t: TransferItem }) {
  const { files, assignFile, openAssignModal, toggleTransferPause, cancelTransfer, showToast } = useWorkspaceStore()
  const file = files.find((f) => f.name === t.fileName)
  const done = t.progress >= 100
  const shares = t.sources?.map((s) => s.share) ?? [100]

  return (
    <div className="space-y-4 p-6">
      <div className="flex items-start gap-4">
        <FileIcon kind={t.kind} size={56} />
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-[20px] font-medium tracking-[-0.02em] text-ink">{t.fileName}</h2>
          <p className="mt-1 text-[13px] text-muted">
            {t.direction === 'incoming' ? 'From' : 'To your team, from'} {t.from} · {t.size}
            {!done && !t.paused && ` · ${t.speed} · ${t.eta} left`}
          </p>
          <p className="mt-0.5 text-[12.5px] text-faint">{t.folderPath}</p>
        </div>
      </div>

      <div className="flex gap-2">
        <Button variant="secondary" icon={FolderOpenIcon} onClick={() => showToast(`Opening ${t.fileName} in ~/AgentDrop`)}>
          Open
        </Button>
        {!done && (
          <Button variant="secondary" icon={t.paused ? PlayIcon : PauseIcon} onClick={() => toggleTransferPause(t.id)}>
            {t.paused ? 'Resume' : 'Pause'}
          </Button>
        )}
        {!done && <IconButton icon={Cancel01Icon} label="Cancel transfer" onClick={() => cancelTransfer(t.id)} className="ring-1 ring-line-strong" />}
        <div className="flex-1" />
        <Button
          variant="primary"
          icon={UserAdd01Icon}
          onClick={() => openAssignModal({ fileName: t.fileName, folderPath: t.folderPath, fileId: file?.id, folderId: file?.folderId, kind: t.kind })}
        >
          Assign
        </Button>
      </div>

      {!done && (
        <div>
          <div className="mb-1.5 flex justify-between text-[12.5px]">
            <span className="text-muted">{t.paused ? 'Paused' : t.connection === 'Direct P2P' ? 'Streaming peer-to-peer' : 'Streaming via cloud fallback'}</span>
            <span className="font-medium tabular-nums text-ink">{t.progress}%</span>
          </div>
          <ProgressBar value={t.progress} paused={t.paused} height={8} />
        </div>
      )}

      {file?.sourceChangedWarning && (
        <Callout tone="warn" title="Built from an outdated file" action={<Button size="xs" variant="secondary">Review changes</Button>}>
          {file.sourceChangedWarning}
        </Callout>
      )}

      {t.sources && (
        <Card>
          <CardHeader title="Chunk swarm" size="md" eyebrow={`${t.chunks?.toLocaleString()} chunks · BLAKE3 verified`} />
          <div className="mt-4 space-y-4">
            <ChunkGrid progress={t.progress} shares={shares} cells={128} />
            <div className="space-y-3">
              {t.sources.map((s) => (
                <UsageBar key={s.label} percent={s.share} maxWidth={150} caption={`${s.source} · ${s.label}`} />
              ))}
            </div>
          </div>
          <div className="mt-4 flex flex-wrap gap-x-4 gap-y-1.5 text-[11.5px] text-muted">
            {t.sources.map((s, i) => (
              <span key={s.label} className="flex items-center gap-1.5">
                <span className={cn('h-2.5 w-2.5 rounded-[3px]', SOURCE_SWATCH[i])} />
                {s.source}
              </span>
            ))}
            <span className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-[3px] bg-heat-0" /> Pending
            </span>
          </div>
        </Card>
      )}

      <Card>
        <CardHeader title="Assign this drop" size="md" />
        <div className="mt-4">
          <AssignForm
            defaultNote=""
            onSubmit={(id, note, status) => {
              openAssignModal({ fileName: t.fileName, folderPath: t.folderPath, fileId: file?.id, folderId: file?.folderId, kind: t.kind })
              assignFile(id, note, status)
            }}
          />
        </div>
      </Card>

      <div className="flex items-center gap-2 px-1 text-[12px] text-muted">
        <Icon icon={ShieldKeyIcon} size={14} />
        Encrypted on the sender’s device. Relays and storage never see the content.
      </div>
    </div>
  )
}

export function DropsPage() {
  const { transfers, pauseAllTransfers, resumeAllTransfers, openDropModal } = useWorkspaceStore()
  const [tab, setTab] = useState<Tab>('incoming')
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(transfers[0]?.id ?? null)

  const lists = useMemo(
    () => ({
      incoming: transfers.filter((t) => t.direction === 'incoming' && t.progress < 100),
      outgoing: transfers.filter((t) => t.direction === 'outgoing' && t.progress < 100),
      completed: transfers.filter((t) => t.progress >= 100),
    }),
    [transfers]
  )
  const shown = lists[tab].filter((t) => !query || t.fileName.toLowerCase().includes(query.toLowerCase()))
  const selected = transfers.find((t) => t.id === selectedId) ?? shown[0]
  const anyActive = transfers.some((t) => t.progress < 100 && !t.paused)

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="Drops"
          subtitle="Files arriving and leaving, live. Pick one to see where its chunks come from."
          actions={
            <>
              <Button variant="secondary" icon={anyActive ? PauseIcon : PlayIcon} onClick={anyActive ? pauseAllTransfers : resumeAllTransfers}>
                {anyActive ? 'Pause all' : 'Resume all'}
              </Button>
              <Button variant="primary" icon={PlusSignIcon} onClick={() => openDropModal()}>
                Drop files
              </Button>
            </>
          }
          tabs={
            <Tabs
              value={tab}
              onChange={setTab}
              tabs={[
                { value: 'incoming', label: 'Incoming', count: lists.incoming.length },
                { value: 'outgoing', label: 'Outgoing', count: lists.outgoing.length },
                { value: 'completed', label: 'Completed', count: lists.completed.length },
              ]}
            />
          }
        />

        <div className="mb-4 grid grid-cols-3 gap-3">
          {[
            { icon: Download04Icon, label: 'Receiving', value: `${lists.incoming.length} files`, live: lists.incoming.some((t) => !t.paused) },
            { icon: Upload04Icon, label: 'Sending', value: `${lists.outgoing.length} files`, live: lists.outgoing.some((t) => !t.paused) },
            { icon: Alert02Icon, label: 'Cloud fallback', value: `${transfers.filter((t) => t.connection === 'Cloud fallback' && t.progress < 100).length} active`, live: false },
          ].map((s) => (
            <div key={s.label} className="flex items-center gap-3 rounded-[12px] bg-card px-4 py-3 ring-1 ring-inset ring-line">
              <span className="grid h-9 w-9 place-items-center rounded-[10px] bg-white text-ink-2 ring-1 ring-line">
                <Icon icon={s.icon} size={18} />
              </span>
              <div className="flex-1">
                <div className="eyebrow">{s.label}</div>
                <div className="text-[15px] font-medium text-ink">{s.value}</div>
              </div>
              {s.live && <StatusDot tone="brand" live />}
            </div>
          ))}
        </div>

        <SearchInput value={query} onChange={setQuery} placeholder="Search drops" className="mb-3" />

        <div className="space-y-1">
          {shown.map((t) => (
            <DropRow key={t.id} t={t} selected={selected?.id === t.id} onSelect={() => setSelectedId(t.id)} />
          ))}
          {shown.length === 0 && (
            <EmptyState
              icon={tab === 'outgoing' ? Upload04Icon : Download04Icon}
              title={query ? 'No drops match your search' : `Nothing ${tab} right now`}
              body="Drop files to send them peer-to-peer to everyone in the folder."
              action={
                <Button variant="primary" icon={PlusSignIcon} onClick={() => openDropModal()}>
                  Drop files
                </Button>
              }
            />
          )}
        </div>

        <ThroughputCard />
      </div>

      {selected && (
        <aside className="scroll-thin w-[400px] 2xl:w-[460px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <DropDetail key={selected.id} t={selected} />
        </aside>
      )}
    </div>
  )
}
