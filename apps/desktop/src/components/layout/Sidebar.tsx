import {
  Activity01Icon,
  ArrowDataTransferVerticalIcon,
  ArrowDown01Icon,
  BotIcon,
  Cancel01Icon,
  Database01Icon,
  Folder01Icon,
  GitBranchIcon,
  HelpCircleIcon,
  Home01Icon,
  Note01Icon,
  Search01Icon,
  Settings01Icon,
  TaskDone01Icon,
  Tick02Icon,
  UserAdd01Icon,
} from '@hugeicons/core-free-icons'
import type { IconSvgElement } from '@hugeicons/react'
import { useState } from 'react'
import { NavLink, useNavigate } from 'react-router-dom'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Badge, Button, Icon, LogoMark, Popover, ProgressBar } from '../ui'

interface NavEntry {
  to: string
  label: string
  icon: IconSvgElement
  end?: boolean
  count?: number
  hot?: boolean
}

function NavItem({ item, collapsed }: { item: NavEntry; collapsed: boolean }) {
  return (
    <NavLink
      to={item.to}
      end={item.end}
      title={collapsed ? item.label : undefined}
      className={({ isActive }) =>
        cn(
          'group flex h-9 items-center gap-3 rounded-[9px] text-[14px] transition-colors',
          collapsed ? 'w-9 justify-center' : 'px-2.5',
          isActive ? 'bg-pill font-medium text-ink' : 'text-ink-2 hover:bg-pill/70 hover:text-ink'
        )
      }
    >
      <span className="relative">
        <Icon icon={item.icon} size={19} />
        {collapsed && item.count ? (
          <span className="absolute -right-1.5 -top-1 h-2 w-2 rounded-full bg-brand-600 ring-2 ring-frame" />
        ) : null}
      </span>
      {!collapsed && (
        <>
          <span className="flex-1 truncate">{item.label}</span>
          {item.count ? (
            <span
              className={cn(
                'min-w-[22px] rounded-full px-1.5 text-center text-[11px] font-semibold tabular-nums leading-[20px]',
                item.hot ? 'bg-brand-600 text-white' : 'bg-pill-strong text-ink-2'
              )}
            >
              {item.count}
            </span>
          ) : null}
        </>
      )}
    </NavLink>
  )
}

function BottomItem({
  icon,
  label,
  onClick,
  collapsed,
  badge,
}: {
  icon: IconSvgElement
  label: string
  onClick: () => void
  collapsed: boolean
  badge?: number
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      title={collapsed ? label : undefined}
      className={cn(
        'flex h-9 items-center gap-3 rounded-[9px] text-[14px] text-ink-2 transition-colors hover:bg-pill/70 hover:text-ink',
        collapsed ? 'w-9 justify-center' : 'px-2.5'
      )}
    >
      <Icon icon={icon} size={19} />
      {!collapsed && <span className="flex-1 text-left">{label}</span>}
      {!collapsed && badge ? (
        <span className="grid h-[18px] min-w-[18px] place-items-center rounded-full bg-bad-dot px-1 text-[10.5px] font-semibold text-white">
          {badge}
        </span>
      ) : null}
    </button>
  )
}

export function Sidebar() {
  const navigate = useNavigate()
  const [wsOpen, setWsOpen] = useState(false)
  const {
    sidebarCollapsed: collapsed,
    workspace,
    workspaces,
    setWorkspace,
    transfers,
    assignments,
    branches,
    agents,
    promoDismissed,
    dismissPromo,
    setConnectAgentOpen,
    setInviteOpen,
    openSettings,
    settings,
    showToast,
  } = useWorkspaceStore()

  const activeTransfers = transfers.filter((t) => t.progress < 100).length
  const needsReview = assignments.filter((a) => a.status === 'Needs review').length
  const reviewBranches = branches.filter((b) => b.status === 'Ready for review' || b.status === 'Conflict').length
  const workingAgents = agents.filter((a) => a.status === 'Working').length

  const main: NavEntry[] = [
    { to: '/', label: 'Home', icon: Home01Icon, end: true },
    { to: '/drops', label: 'Drops', icon: ArrowDataTransferVerticalIcon, count: activeTransfers, hot: true },
    { to: '/assignments', label: 'Assignments', icon: TaskDone01Icon, count: needsReview },
    { to: '/files', label: 'Files', icon: Folder01Icon },
    { to: '/docs', label: 'Docs', icon: Note01Icon },
    { to: '/branches', label: 'Branches', icon: GitBranchIcon, count: reviewBranches },
    { to: '/agents', label: 'Agents', icon: BotIcon, count: workingAgents },
    { to: '/search', label: 'Search', icon: Search01Icon },
    { to: '/audit', label: 'Audit log', icon: Activity01Icon },
  ]

  return (
    <aside
      className={cn(
        'flex shrink-0 select-none flex-col pb-3 transition-[width] duration-200',
        collapsed ? 'w-[64px] items-center px-2' : 'w-[244px] px-3'
      )}
    >
      {/* Brand + workspace */}
      {collapsed ? (
        <button type="button" onClick={() => navigate('/')} className="mb-5 mt-1" aria-label="Home">
          <LogoMark size={30} />
        </button>
      ) : (
        <Popover
          open={wsOpen}
          onClose={() => setWsOpen(false)}
          align="left"
          width={232}
          anchor={
            <button
              type="button"
              onClick={() => setWsOpen((v) => !v)}
              className="mb-4 flex w-full items-center gap-2.5 rounded-[10px] px-1.5 py-1.5 text-left transition-colors hover:bg-pill/70"
            >
              <LogoMark size={30} />
              <span className="min-w-0 flex-1">
                <span className="flex items-center gap-1.5">
                  <span className="text-[16px] font-semibold tracking-[-0.025em] text-ink">AgentDrop</span>
                  <Badge tone="lav" className="!h-[19px] !px-1.5 !text-[10.5px]">
                    Team
                  </Badge>
                </span>
                <span className="block truncate text-[12px] text-muted">{workspace}</span>
              </span>
              <Icon icon={ArrowDown01Icon} size={15} className="text-muted" />
            </button>
          }
        >
          <div className="px-4 pb-1.5 pt-3 eyebrow">Workspaces</div>
          {workspaces.map((ws) => (
            <button
              key={ws}
              type="button"
              onClick={() => {
                setWorkspace(ws)
                setWsOpen(false)
              }}
              className="flex w-full items-center gap-2.5 px-4 py-2 text-left text-[13.5px] hover:bg-panel"
            >
              <span className="grid h-6 w-6 place-items-center rounded-md bg-pill text-[11px] font-semibold text-ink-2">{ws[0]}</span>
              <span className="flex-1">{ws}</span>
              {ws === workspace && <Icon icon={Tick02Icon} size={16} className="text-brand-600" />}
            </button>
          ))}
          <div className="border-t border-line p-2">
            <Button
              variant="ghost"
              size="sm"
              block
              className="!justify-start"
              onClick={() => {
                setWsOpen(false)
                showToast('New workspace setup is coming soon')
              }}
            >
              + New workspace
            </Button>
          </div>
        </Popover>
      )}

      <nav className="flex flex-col gap-0.5" aria-label="Main">
        {main.map((item) => (
          <NavItem key={item.to} item={item} collapsed={collapsed} />
        ))}
      </nav>

      <div className="flex-1" />

      {/* Promo card: Agents are free */}
      {!collapsed && !promoDismissed && (
        <div className="mb-3 rounded-[13px] bg-white p-3.5 ring-1 ring-line">
          <div className="mb-1.5 flex items-center justify-between">
            <span className="text-[13.5px] font-semibold text-ink">Agents are free</span>
            <button type="button" aria-label="Dismiss" onClick={dismissPromo} className="rounded p-0.5 text-faint hover:text-ink">
              <Icon icon={Cancel01Icon} size={13} />
            </button>
          </div>
          <p className="mb-3 text-[12.5px] leading-relaxed text-muted">
            Connect Claude Code, Cursor or Codex in one click. You only pay for people.
          </p>
          <Button variant="soft" size="sm" onClick={() => setConnectAgentOpen(true)}>
            Connect agent
          </Button>
        </div>
      )}

      {/* Storage meter */}
      {!collapsed && (
        <button
          type="button"
          onClick={() => openSettings('storage')}
          className="mb-2 rounded-[11px] px-2.5 py-2 text-left transition-colors hover:bg-pill/70"
        >
          <div className="mb-1.5 flex items-center justify-between text-[12px]">
            <span className="flex items-center gap-1.5 font-medium text-ink-2">
              <Icon icon={Database01Icon} size={14} />
              {settings.storageTier === 'local' ? 'Local + P2P' : settings.storageTier === 'byo' ? 'Your R2 bucket' : 'Managed cache'}
            </span>
            <span className="tabular-nums text-muted">64 / 100 GB</span>
          </div>
          <ProgressBar value={64} height={4} />
        </button>
      )}

      <div className="flex flex-col gap-0.5">
        <BottomItem icon={UserAdd01Icon} label="Invite your team" onClick={() => setInviteOpen(true)} collapsed={collapsed} />
        <BottomItem icon={Settings01Icon} label="Settings" onClick={() => openSettings('general')} collapsed={collapsed} badge={1} />
        <BottomItem icon={HelpCircleIcon} label="Help" onClick={() => showToast('Docs open at agentdrop.dev/docs')} collapsed={collapsed} />
      </div>
    </aside>
  )
}
