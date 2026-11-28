import {
  Alert02Icon,
  ArrowDataTransferVerticalIcon,
  ArrowRight01Icon,
  ArrowUpRight01Icon,
  GitBranchIcon,
  InformationCircleIcon,
  PlusSignIcon,
  TaskDone01Icon,
} from '@hugeicons/core-free-icons'
import { useNavigate } from 'react-router-dom'
import { Page, PageHeader } from '../components/layout/Page'
import {
  ActorAvatar,
  AgentAvatar,
  Avatar,
  Badge,
  Button,
  Card,
  CardHeader,
  Divider,
  FileIcon,
  Gauge,
  Heatmap,
  HeatLegend,
  Icon,
  LiveStamp,
  Stat,
  StatusDot,
  UsageBar,
} from '../components/ui'
import { CURRENT_USER, SYNC_HEATMAP } from '../data/mockData'
import { useWorkspaceStore } from '../store/useWorkspaceStore'

function greeting() {
  const h = new Date().getHours()
  return h < 12 ? 'Good morning' : h < 18 ? 'Good afternoon' : 'Good evening'
}

export function HomePage() {
  const navigate = useNavigate()
  const { transfers, agents, branches, assignments, activity, openDropModal, mergeBranch, teammates } = useWorkspaceStore()

  const active = transfers.filter((t) => t.progress < 100)
  const recent = [...active, ...transfers.filter((t) => t.progress >= 100)].slice(0, 5)
  const working = agents.filter((a) => a.status === 'Working')
  const reviewBranches = branches.filter((b) => b.status === 'Ready for review' || b.status === 'Conflict')
  const reviewAssignments = assignments.filter((a) => a.status === 'Needs review')
  const streakFrom = 12

  return (
    <Page>
      <PageHeader
        title="Home"
        subtitle={`${greeting()}, ${CURRENT_USER.name.split(' ')[0]}. ${active.length} files are moving and ${reviewBranches.length + reviewAssignments.length} things need you.`}
        actions={
          <Button variant="primary" icon={PlusSignIcon} onClick={() => openDropModal()}>
            Drop files
          </Button>
        }
        aside={
          <span className="ml-3">
            <LiveStamp>
              <Icon icon={ArrowDataTransferVerticalIcon} size={20} />
            </LiveStamp>
          </span>
        }
      />

      {/* Row 1: headline stats */}
      <div className="grid grid-cols-2 gap-4 xl:grid-cols-[1fr_1fr_1.55fr] [&>*:last-child]:col-span-2 xl:[&>*:last-child]:col-span-1">
        <Card>
          <Stat value="412 MB/s" label="Swarm speed" hint={<span title="Combined speed across all live transfers"><Icon icon={InformationCircleIcon} size={12} /></span>} />
          <div className="mt-3">
            <Gauge value={62} label="From LAN" sub="62%" />
          </div>
        </Card>

        <Card>
          <Stat value={agents.length} label="Agents connected" />
          <Divider className="my-3.5" />
          <div className="space-y-2.5">
            {agents.slice(0, 3).map((a) => (
              <button
                key={a.id}
                type="button"
                onClick={() => navigate('/agents')}
                className="flex w-full items-center gap-2.5 text-left text-[13px] text-ink-2 hover:text-ink"
              >
                <StatusDot tone={a.status === 'Working' ? 'ok' : 'idle'} live={a.status === 'Working'} />
                <span className="flex-1 truncate">
                  <span className="font-medium text-ink">{a.tool}</span> · {a.status === 'Working' ? a.currentAssignment : 'idle'}
                </span>
              </button>
            ))}
          </div>
          <button type="button" onClick={() => navigate('/agents')} className="mt-3 text-[12.5px] font-medium text-brand-700 hover:underline">
            {working.length} working · view all
          </button>
        </Card>

        <Card>
          <div className="flex items-start justify-between">
            <Stat value="2.4 TB" label="Moved peer-to-peer" />
            <Badge tone="ok" icon={ArrowUpRight01Icon}>
              18% this week
            </Badge>
          </div>
          <Divider className="my-3.5" />
          <p className="text-[13.5px] text-ink-2">
            You saved <span className="font-semibold text-ink">$186</span> in cloud egress this month.
          </p>
          <div className="mt-4 flex h-[26px] overflow-hidden rounded-[6px] text-[11.5px] font-medium">
            <div className="flex items-center gap-1.5 bg-brand-700 px-3 text-white" style={{ width: '78%' }}>
              LAN + WAN peers <span className="opacity-70">78%</span>
            </div>
            <div className="flex flex-1 items-center justify-center bg-brand-200 text-brand-800">S3 / R2</div>
          </div>
          <div className="mt-2.5 flex justify-between text-[11.5px] text-muted">
            <span>Chunks verified with BLAKE3</span>
            <span>0 corrupted</span>
          </div>
        </Card>
      </div>

      {/* Row 2: live drops + streak */}
      <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-[1.05fr_1fr]">
        <Card>
          <CardHeader
            title="Incoming drops"
            eyebrow={
              <span className="flex items-center gap-1.5">
                <StatusDot tone="brand" live /> Live | {active.length} active
              </span>
            }
          />
          <div className="mt-5 space-y-3.5">
            {recent.map((t) => (
              <button key={t.id} type="button" onClick={() => navigate('/drops')} className="block w-full text-left">
                <UsageBar
                  icon={<FileIcon kind={t.kind} size={24} />}
                  percent={t.progress}
                  maxWidth={150}
                  caption={
                    <>
                      {t.fileName} · {t.from.split(' ')[0]}
                      {t.progress < 100 && !t.paused ? ` · ${t.speed}` : t.paused ? ' · paused' : ''}
                    </>
                  }
                  trailing={<ActorAvatar name={t.from} type={t.from.includes('Agent') || t.from.includes('Sandbox') ? 'agent' : 'human'} size={22} />}
                />
              </button>
            ))}
          </div>
          <Button variant="ghost" size="sm" iconRight={ArrowRight01Icon} className="-ml-2 mt-4" onClick={() => navigate('/drops')}>
            Open all drops
          </Button>
        </Card>

        <Card>
          <CardHeader title="38 day sync streak" eyebrow="Longest streak | 52 days" />
          <div className="mt-4">
            <Heatmap weeks={SYNC_HEATMAP} months={['Aug', 'Sep', 'Oct', 'Nov']} streakFrom={streakFrom} />
          </div>
          <div className="mt-4 flex items-center justify-between">
            <HeatLegend />
            <span className="flex items-center gap-1.5 text-[11.5px] text-muted">
              <span className="h-3 w-3 rounded-[3px] ring-[1.5px] ring-streak" /> Current streak
            </span>
          </div>
        </Card>
      </div>

      {/* Row 3: needs your review */}
      <Card className="mt-4">
        <CardHeader title="Needs your review" eyebrow={`${reviewBranches.length + reviewAssignments.length} items`} />
        <div className="mt-3 divide-y divide-line-strong/60">
          {reviewBranches.map((b) => {
            const agent = agents.find((a) => a.id === b.agentId)
            return (
              <div key={b.id} className="flex items-center gap-4 py-3.5">
                <AgentAvatar size={34} />
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2 text-[14px] text-ink">
                    <span className="font-medium">{agent?.handle}</span>
                    <span className="text-muted">·</span>
                    <Icon icon={GitBranchIcon} size={14} className="text-muted" />
                    <span className="font-mono text-[12.5px]">{b.name}</span>
                    <span className="text-muted">· {b.changes.length} files changed</span>
                  </div>
                  <div className="mt-0.5 truncate text-[12.5px] text-muted">{b.task}</div>
                </div>
                {b.staleWarning && (
                  <Badge tone="warn" icon={Alert02Icon}>
                    Stale: {b.staleWarning.replace('Built on ', 'built on ')}
                  </Badge>
                )}
                {b.status === 'Conflict' && (
                  <Badge tone="bad" icon={Alert02Icon}>
                    Conflict
                  </Badge>
                )}
                <Button size="sm" variant="secondary" onClick={() => navigate(`/branches?b=${b.id}`)}>
                  Review diff
                </Button>
                {b.status === 'Ready for review' && !b.staleWarning && (
                  <Button size="sm" variant="primary" onClick={() => mergeBranch(b.id)}>
                    Approve & merge
                  </Button>
                )}
              </div>
            )
          })}
          {reviewAssignments.map((a) => {
            const agent = agents.find((x) => x.id === a.assignedToId)
            const tm = teammates.find((x) => x.id === a.assignedToId)
            return (
              <div key={a.id} className="flex items-center gap-4 py-3.5">
                <FileIcon kind={a.kind} size={34} />
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2 text-[14px] text-ink">
                    <span className="font-medium">{a.fileName}</span>
                    <span className="text-muted">· from {agent?.handle ?? tm?.name}</span>
                  </div>
                  <div className="mt-0.5 truncate text-[12.5px] text-muted">{a.instructions}</div>
                </div>
                <Badge tone="lav" icon={TaskDone01Icon}>
                  Needs review
                </Badge>
                <Button size="sm" variant="secondary" onClick={() => navigate(`/assignments?a=${a.id}`)}>
                  Open
                </Button>
              </div>
            )
          })}
        </div>
      </Card>

      {/* Row 4: activity */}
      <Card className="mt-4">
        <CardHeader title="Recent activity" size="md" action={<Button size="xs" variant="ghost" onClick={() => navigate('/audit')}>Audit log</Button>} />
        <div className="mt-3 grid grid-cols-1 gap-x-8 xl:grid-cols-2">
          {activity.slice(0, 6).map((e) => (
            <div key={e.id} className="flex items-center gap-3 border-b border-line-strong/50 py-2.5 last:border-0">
              {e.actorType === 'agent' ? <AgentAvatar size={26} /> : <Avatar name={e.actorName} size={26} />}
              <div className="min-w-0 flex-1 text-[13px] text-ink-2">
                <span className="font-medium text-ink">{e.actorName}</span> {e.action}{' '}
                <span className="font-medium text-ink">{e.target}</span>
              </div>
              <span className="shrink-0 text-[11.5px] text-muted">{e.timestamp.replace('Today at ', '')}</span>
            </div>
          ))}
        </div>
      </Card>
    </Page>
  )
}
