import {
  BotIcon,
  Cancel01Icon,
  CloudIcon,
  ComputerIcon,
  Copy01Icon,
  File01Icon,
  Folder01Icon,
  PlusSignIcon,
  ZapIcon,
} from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { PageHeader } from '../components/layout/Page'
import {
  AgentAvatar,
  Badge,
  Button,
  Card,
  EmptyState,
  Icon,
  IconButton,
  SearchInput,
  Segmented,
  StatusDot,
} from '../components/ui'
import { cn } from '../lib/cn'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import type { AgentItem } from '../types/workspace'

const PERMISSION_TONE = { Read: 'neutral', Append: 'lav', Write: 'ok', 'Branch only': 'brand' } as const

function AgentDetail({ agent, onClose }: { agent: AgentItem; onClose: () => void }) {
  const { disconnectAgent, settings, showToast, openSettings } = useWorkspaceStore()
  return (
    <div className="p-6">
      <div className="flex items-start gap-4">
        <AgentAvatar size={56} working={agent.status === 'Working'} />
        <div className="min-w-0 flex-1">
          <h2 className="text-[20px] font-medium tracking-[-0.02em] text-ink">{agent.name}</h2>
          <p className="text-[13px] text-muted">
            {agent.handle} · {agent.protocol}
          </p>
          <div className="mt-2 flex gap-1.5">
            <Badge tone="brand">{agent.tool}</Badge>
            <Badge icon={agent.connection === 'Local' ? ComputerIcon : CloudIcon}>{agent.connection}</Badge>
          </div>
        </div>
        <IconButton icon={Cancel01Icon} label="Close" onClick={onClose} />
      </div>

      <div className="mt-6 grid grid-cols-2 gap-3">
        <Card padded={false} className="p-3.5">
          <div className="eyebrow">Status</div>
          <div className="mt-1.5 flex items-center gap-2 text-[14px] font-medium text-ink">
            <StatusDot tone={agent.status === 'Working' ? 'ok' : 'idle'} live={agent.status === 'Working'} />
            {agent.status}
          </div>
          <div className="mt-0.5 text-[12px] text-muted">{agent.lastSeen}</div>
        </Card>
        <Card padded={false} className="p-3.5">
          <div className="eyebrow">Tokens saved</div>
          <div className="mt-1.5 flex items-center gap-1.5 text-[14px] font-medium text-ink">
            <Icon icon={ZapIcon} size={15} className="text-brand-600" />
            {agent.tokensSaved ?? '—'}
          </div>
          <div className="mt-0.5 text-[12px] text-muted">vs. reading whole files</div>
        </Card>
      </div>

      <div className="mt-6">
        <div className="mb-2 text-[14px] font-medium text-ink">Current task</div>
        {agent.currentAssignment ? (
          <div className="flex items-center gap-3 rounded-[11px] bg-card px-3.5 py-3 ring-1 ring-inset ring-line">
            <Icon icon={File01Icon} size={18} className="text-ink-2" />
            <span className="text-[13.5px] text-ink">{agent.currentAssignment}</span>
          </div>
        ) : (
          <div className="text-[13px] text-muted">Waiting for work. Assign a file to {agent.handle}.</div>
        )}
      </div>

      <div className="mt-6">
        <div className="mb-2 text-[14px] font-medium text-ink">Folder access</div>
        <div className="divide-y divide-line rounded-[12px] ring-1 ring-line">
          {agent.folderAccess.map((f) => (
            <div key={f.path} className="flex items-center gap-3 px-3.5 py-3">
              <Icon icon={Folder01Icon} size={17} className="text-ink-2" />
              <span className="flex-1 text-[13.5px] text-ink">{f.path}</span>
              <Badge tone={PERMISSION_TONE[f.permission]}>{f.permission}</Badge>
            </div>
          ))}
        </div>
        <p className="mt-2 text-[12px] text-muted">
          Uses a short-lived token (TTL {settings.tokenTtl}). It can’t see any other folder.
        </p>
      </div>

      <div className="mt-6">
        <div className="mb-2 text-[14px] font-medium text-ink">MCP endpoint</div>
        <div className="flex items-center gap-2 rounded-[10px] bg-ink px-3.5 py-2.5 font-mono text-[12px] text-[#E8E6E1]">
          <span className="flex-1 truncate">{settings.mcpEndpoint}</span>
          <button type="button" aria-label="Copy endpoint" onClick={() => showToast('Endpoint copied')} className="text-[#A9A6A0] hover:text-white">
            <Icon icon={Copy01Icon} size={15} />
          </button>
        </div>
      </div>

      <div className="mt-7 grid grid-cols-2 gap-2">
        <Button variant="secondary" onClick={() => openSettings('agents')}>
          Manage access
        </Button>
        <Button variant="danger" onClick={() => disconnectAgent(agent.id)}>
          Disconnect
        </Button>
      </div>
    </div>
  )
}

export function AgentsPage() {
  const { agents, setConnectAgentOpen } = useWorkspaceStore()
  const [filter, setFilter] = useState<'all' | 'Local' | 'Cloud'>('all')
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(agents[0]?.id ?? null)

  const shown = agents.filter(
    (a) => (filter === 'all' || a.connection === filter) && (!query || `${a.name} ${a.handle} ${a.tool}`.toLowerCase().includes(query.toLowerCase()))
  )
  const selected = agents.find((a) => a.id === selectedId)
  const working = agents.filter((a) => a.status === 'Working').length

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="Agents"
          subtitle={`${agents.length} connected · ${working} working now · agents are always free`}
          actions={
            <Button variant="primary" icon={PlusSignIcon} onClick={() => setConnectAgentOpen(true)}>
              Connect agent
            </Button>
          }
        />
        <div className="mb-4 flex items-center gap-3">
          <Segmented
            value={filter}
            onChange={setFilter}
            options={[
              { value: 'all', label: 'All', count: agents.length },
              { value: 'Local', label: 'Local', icon: ComputerIcon },
              { value: 'Cloud', label: 'Cloud', icon: CloudIcon },
            ]}
          />
          <SearchInput value={query} onChange={setQuery} placeholder="Search agents" className="w-[260px]" />
        </div>

        <div className="overflow-hidden rounded-[14px] bg-white ring-1 ring-line">
          <div className="grid grid-cols-[minmax(0,2fr)_1fr_1fr_1.4fr] gap-3 border-b border-line bg-card px-4 py-2.5 text-[12px] font-medium text-muted">
            <span>Agent</span>
            <span>Runs</span>
            <span>Status</span>
            <span>Working on</span>
          </div>
          {shown.map((a) => (
            <button
              key={a.id}
              type="button"
              onClick={() => setSelectedId(a.id)}
              className={cn(
                'grid w-full grid-cols-[minmax(0,2fr)_1fr_1fr_1.4fr] items-center gap-3 border-b border-line px-4 py-3 text-left text-[13.5px] last:border-0',
                selectedId === a.id ? 'bg-brand-50' : 'hover:bg-panel'
              )}
            >
              <span className="flex min-w-0 items-center gap-3">
                <AgentAvatar size={34} />
                <span className="min-w-0">
                  <span className="block truncate font-medium text-ink">{a.name}</span>
                  <span className="block truncate text-[12px] text-muted">
                    {a.handle} · {a.tool}
                  </span>
                </span>
              </span>
              <span className="flex items-center gap-1.5 text-ink-2">
                <Icon icon={a.connection === 'Local' ? ComputerIcon : CloudIcon} size={15} />
                {a.connection}
              </span>
              <span className="flex items-center gap-2 text-ink-2">
                <StatusDot tone={a.status === 'Working' ? 'ok' : 'idle'} live={a.status === 'Working'} />
                {a.status}
              </span>
              <span className="truncate text-ink-2">{a.currentAssignment ?? <span className="text-faint">—</span>}</span>
            </button>
          ))}
          {shown.length === 0 && <EmptyState icon={BotIcon} title="No agents match" />}
        </div>

        <div className="mt-6 grid grid-cols-3 gap-3">
          {[
            { name: 'Claude Code', body: 'Add one line to your MCP config.' },
            { name: 'Cursor', body: 'Settings → MCP → add AgentDrop.' },
            { name: 'Cloud sandbox', body: 'Run agentdropd --headless in E2B, Modal or Docker.' },
          ].map((c) => (
            <Card key={c.name} onClick={() => setConnectAgentOpen(true)}>
              <div className="flex items-center gap-2.5">
                <AgentAvatar size={28} />
                <span className="text-[14px] font-medium text-ink">{c.name}</span>
              </div>
              <p className="mt-2 text-[12.5px] leading-relaxed text-muted">{c.body}</p>
            </Card>
          ))}
        </div>
      </div>

      {selected && (
        <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <AgentDetail key={selected.id} agent={selected} onClose={() => setSelectedId(null)} />
        </aside>
      )}
    </div>
  )
}
