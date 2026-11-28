import {
  Alert02Icon,
  CheckmarkCircle02Icon,
  CreditCardIcon,
  HardDriveIcon,
  InformationCircleIcon,
  Logout01Icon,
  Notification01Icon,
  Search01Icon,
  Settings01Icon,
  SidebarLeftIcon,
  SmartPhone01Icon,
  UserCircleIcon,
} from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Avatar, Badge, Button, Icon, IconButton, Kbd, MenuItem, Popover, StatusDot } from '../ui'

export function TopBar() {
  const navigate = useNavigate()
  const [notifOpen, setNotifOpen] = useState(false)
  const [accountOpen, setAccountOpen] = useState(false)
  const {
    currentUser,
    toggleSidebar,
    sidebarCollapsed,
    notifications,
    markNotificationsRead,
    driveMounted,
    toggleDriveMounted,
    openSettings,
    setInviteOpen,
    showToast,
  } = useWorkspaceStore()
  const unread = notifications.filter((n) => n.unread).length

  return (
    <header data-tauri-drag-region className="flex h-[52px] shrink-0 items-center gap-2 pl-3 pr-4">
      <IconButton
        icon={SidebarLeftIcon}
        label={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
        onClick={toggleSidebar}
      />

      <button
        type="button"
        onClick={() => navigate('/search')}
        className="ml-2 flex h-8 w-[300px] items-center gap-2 rounded-[9px] bg-white/70 px-3 text-[13px] text-muted ring-1 ring-line transition-colors hover:bg-white"
      >
        <Icon icon={Search01Icon} size={15} />
        <span className="flex-1 text-left">Search files, lines, agents…</span>
        <Kbd>Ctrl K</Kbd>
      </button>

      <div data-tauri-drag-region className="flex-1" />

      <button
        type="button"
        onClick={toggleDriveMounted}
        title="Click to mount or unmount the local drive"
        className="mr-1 flex h-8 items-center gap-2 rounded-full bg-white/70 px-3 text-[12.5px] font-medium text-ink-2 ring-1 ring-line hover:bg-white"
      >
        <StatusDot tone={driveMounted ? 'ok' : 'idle'} live={driveMounted} />
        <Icon icon={HardDriveIcon} size={15} />
        {driveMounted ? '~/AgentDrop' : 'Not mounted'}
      </button>

      {/* Notifications */}
      <Popover
        open={notifOpen}
        onClose={() => setNotifOpen(false)}
        width={360}
        anchor={
          <IconButton
            icon={Notification01Icon}
            label="Notifications"
            badge={unread || undefined}
            active={notifOpen}
            onClick={() => setNotifOpen((v) => !v)}
          />
        }
      >
        <div className="flex items-center justify-between px-4 pb-2 pt-3.5">
          <span className="text-[14px] font-semibold text-ink">Notifications</span>
          {unread > 0 && (
            <button type="button" onClick={markNotificationsRead} className="text-[12.5px] font-medium text-brand-700 hover:underline">
              Mark all read
            </button>
          )}
        </div>
        <div className="max-h-[360px] overflow-y-auto pb-2">
          {notifications.map((n) => (
            <button
              key={n.id}
              type="button"
              onClick={() => {
                setNotifOpen(false)
                if (n.to) navigate(n.to)
              }}
              className="flex w-full items-start gap-3 px-4 py-2.5 text-left hover:bg-panel"
            >
              <span
                className={cn(
                  'mt-0.5 grid h-8 w-8 shrink-0 place-items-center rounded-[9px]',
                  n.tone === 'warn' && 'bg-warn-bg text-warn-ink',
                  n.tone === 'ok' && 'bg-ok-bg text-ok-ink',
                  n.tone === 'info' && 'bg-brand-100 text-brand-700'
                )}
              >
                <Icon icon={n.tone === 'warn' ? Alert02Icon : n.tone === 'ok' ? CheckmarkCircle02Icon : InformationCircleIcon} size={16} />
              </span>
              <span className="min-w-0 flex-1">
                <span className="flex items-center gap-2">
                  <span className="text-[13.5px] font-medium text-ink">{n.title}</span>
                  {n.unread && <span className="h-1.5 w-1.5 rounded-full bg-brand-600" />}
                </span>
                <span className="mt-0.5 block text-[12.5px] leading-snug text-muted">{n.body}</span>
              </span>
              <span className="text-[11.5px] text-faint">{n.time}</span>
            </button>
          ))}
        </div>
      </Popover>

      {/* Account */}
      <Popover
        open={accountOpen}
        onClose={() => setAccountOpen(false)}
        width={300}
        anchor={
          <button
            type="button"
            aria-label="Account"
            onClick={() => setAccountOpen((v) => !v)}
            className="ml-1 rounded-full ring-2 ring-transparent transition hover:ring-pill-strong"
          >
            <Avatar name={currentUser.name} initials={currentUser.initials} size={30} />
          </button>
        }
      >
        <div className="flex items-center gap-3 px-4 py-3.5">
          <Avatar name={currentUser.name} initials={currentUser.initials} size={38} />
          <div className="min-w-0 flex-1">
            <div className="text-[14px] font-semibold text-ink">{currentUser.name}</div>
            <div className="truncate text-[12.5px] text-muted">{currentUser.email}</div>
          </div>
          <Badge tone="lav">Team</Badge>
        </div>
        <div className="mx-4 flex items-center justify-between gap-3 rounded-[11px] bg-card px-3.5 py-3">
          <div>
            <div className="text-[13px] font-medium text-ink">Invite teammates</div>
            <div className="text-[11.5px] text-muted">Agents never count as seats</div>
          </div>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => {
              setAccountOpen(false)
              setInviteOpen(true)
            }}
          >
            Invite
          </Button>
        </div>
        <div className="py-2">
          <MenuItem
            icon={UserCircleIcon}
            onClick={() => {
              setAccountOpen(false)
              openSettings('account')
            }}
          >
            Manage account
          </MenuItem>
          <MenuItem
            icon={CreditCardIcon}
            onClick={() => {
              setAccountOpen(false)
              openSettings('billing')
            }}
          >
            Plans and billing
          </MenuItem>
          <MenuItem
            icon={Settings01Icon}
            trailing={<Kbd>Ctrl ,</Kbd>}
            onClick={() => {
              setAccountOpen(false)
              openSettings('general')
            }}
          >
            Settings
          </MenuItem>
          <MenuItem icon={SmartPhone01Icon} onClick={() => showToast('Scan the QR code in Settings > Account')}>
            Get AgentDrop for mobile
          </MenuItem>
        </div>
        <div className="border-t border-line py-2">
          <MenuItem
            icon={Logout01Icon}
            danger
            onClick={() => {
              setAccountOpen(false)
              showToast('Signed out')
            }}
          >
            Sign out
          </MenuItem>
        </div>
      </Popover>
    </header>
  )
}
