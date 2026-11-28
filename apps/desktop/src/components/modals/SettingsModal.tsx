import {
  BotIcon,
  Cancel01Icon,
  CloudIcon,
  Copy01Icon,
  CreditCardIcon,
  Database01Icon,
  LockIcon,
  Notification01Icon,
  Settings02Icon,
  Shield01Icon,
  TestTube01Icon,
  Tick02Icon,
  UserCircleIcon,
  UserGroupIcon,
  CheckmarkCircle02Icon,
  ComputerIcon,
  Wifi01Icon,
  ServerStack01Icon,
} from '@hugeicons/core-free-icons'
import type { IconSvgElement } from '@hugeicons/react'
import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import type { SettingsSection, StorageTier } from '../../types/workspace'
import { Avatar, Badge, Button, Icon, IconButton, Input, Kbd, Modal, ProgressBar, Select, Switch } from '../ui'

const NAV: Array<{ group: string; items: Array<{ id: SettingsSection; label: string; icon: IconSvgElement }> }> = [
  {
    group: 'Settings',
    items: [
      { id: 'general', label: 'General', icon: Settings02Icon },
      { id: 'storage', label: 'Storage & Sync', icon: Database01Icon },
      { id: 'agents', label: 'Agents & MCP', icon: BotIcon },
      { id: 'guardrails', label: 'Guardrails', icon: Shield01Icon },
      { id: 'notifications', label: 'Notifications', icon: Notification01Icon },
      { id: 'experimental', label: 'Experimental', icon: TestTube01Icon },
    ],
  },
  {
    group: 'Account',
    items: [
      { id: 'account', label: 'Account', icon: UserCircleIcon },
      { id: 'team', label: 'Team', icon: UserGroupIcon },
      { id: 'billing', label: 'Plans and Billing', icon: CreditCardIcon },
      { id: 'privacy', label: 'Data and Privacy', icon: LockIcon },
    ],
  },
]

/* ------------------------------ building blocks --------------------------- */

function Section({ title, children, aside }: { title: string; children: ReactNode; aside?: ReactNode }) {
  return (
    <section className="mb-7">
      <div className="mb-2.5 flex items-center justify-between">
        <h3 className="text-[14.5px] font-semibold text-ink">{title}</h3>
        {aside}
      </div>
      {children}
    </section>
  )
}

function Group({ children }: { children: ReactNode }) {
  return <div className="divide-y divide-line-strong/60 rounded-[14px] bg-card px-5">{children}</div>
}

function Row({ title, description, control }: { title: string; description?: ReactNode; control: ReactNode }) {
  return (
    <div className="flex items-center gap-6 py-4">
      <div className="min-w-0 flex-1">
        <div className="text-[14px] font-medium text-ink">{title}</div>
        {description && <div className="mt-0.5 text-[13px] leading-snug text-muted">{description}</div>}
      </div>
      <div className="shrink-0">{control}</div>
    </div>
  )
}

function ToggleRow({ title, description, value, onChange }: { title: string; description?: string; value: boolean; onChange: (v: boolean) => void }) {
  return <Row title={title} description={description} control={<Switch label={title} checked={value} onChange={onChange} />} />
}

/* --------------------------------- sections -------------------------------- */

function GeneralSection() {
  const { settings, updateSettings, driveMounted, toggleDriveMounted } = useWorkspaceStore()
  return (
    <>
      <Section title="App">
        <Group>
          <ToggleRow title="Open at login" description="Start AgentDrop quietly in the menu bar." value={settings.launchAtLogin} onChange={(v) => updateSettings({ launchAtLogin: v })} />
          <ToggleRow title="Agent HUD in the tray" description="See live transfers, agent edits and rollbacks from the menu bar." value={settings.showTrayHud} onChange={(v) => updateSettings({ showTrayHud: v })} />
        </Group>
      </Section>
      <Section title="Local drive">
        <Group>
          <Row
            title="Drive mounted"
            description="Shows AgentDrop as a normal folder in Finder or Explorer. No driver install needed."
            control={<Switch label="Drive mounted" checked={driveMounted} onChange={toggleDriveMounted} />}
          />
          <Row title="Folder location" control={<Input value={settings.mountPath} onChange={(e) => updateSettings({ mountPath: e.target.value })} className="!h-9 w-[220px] font-mono !text-[12.5px]" />} />
          <ToggleRow title="Mount when the app starts" value={settings.autoMount} onChange={(v) => updateSettings({ autoMount: v })} />
        </Group>
      </Section>
      <Section title="Keyboard shortcuts">
        <Group>
          {[
            ['Search everything', 'Ctrl K'],
            ['Open settings', 'Ctrl ,'],
            ['Collapse sidebar', 'Ctrl \\'],
            ['Close a window or panel', 'Esc'],
          ].map(([label, keys]) => (
            <Row key={label} title={label} control={<Kbd>{keys}</Kbd>} />
          ))}
        </Group>
      </Section>
    </>
  )
}

const TIERS: Array<{ id: StorageTier; title: string; plan: string; body: string; icon: IconSvgElement }> = [
  { id: 'local', title: 'Local-first P2P', plan: 'Free', body: 'Peer-to-peer over QUIC. $0 cloud cost. Files are reachable while a teammate holding them is online.', icon: Wifi01Icon },
  { id: 'byo', title: 'Bring your own S3 / R2', plan: 'Pro', body: 'Encrypted chunks in your own bucket, so files are always available.', icon: Database01Icon },
  { id: 'managed', title: 'Managed edge cache', plan: 'Team', body: '1 TB+ hosted by us. Cloud sandboxes load workspaces at multi-Gbps.', icon: CloudIcon },
]

function StorageSection() {
  const { settings, updateSettings, showToast } = useWorkspaceStore()
  return (
    <>
      <Section title="Where your files live">
        <div className="grid grid-cols-3 gap-3">
          {TIERS.map((t) => {
            const active = settings.storageTier === t.id
            return (
              <button
                key={t.id}
                type="button"
                onClick={() => updateSettings({ storageTier: t.id })}
                className={cn(
                  'relative rounded-[14px] p-4 text-left ring-1 ring-inset transition-colors',
                  active ? 'bg-lav-bg/60 ring-2 ring-lav-line' : 'bg-card ring-line hover:bg-card-hover'
                )}
              >
                {active && (
                  <span className="absolute right-3 top-3 grid h-5 w-5 place-items-center rounded-full bg-lav-ink text-white">
                    <Icon icon={Tick02Icon} size={12} strokeWidth={2.4} />
                  </span>
                )}
                <Icon icon={t.icon} size={22} className="text-ink-2" />
                <div className="mt-3 text-[14px] font-semibold text-ink">{t.title}</div>
                <div className="mt-0.5 text-[11.5px] font-medium text-lav-ink">{t.plan}</div>
                <p className="mt-1.5 text-[12.5px] leading-snug text-muted">{t.body}</p>
              </button>
            )
          })}
        </div>
      </Section>

      {settings.storageTier === 'byo' && (
        <Section title="Bucket">
          <div className="flex items-center gap-3 rounded-[14px] bg-white px-4 py-3 ring-1 ring-line">
            <span className="text-[13.5px] font-medium text-ink">Bucket</span>
            <span className="flex-1 truncate font-mono text-[12.5px] text-ink-2">{settings.bucket}</span>
            <Badge tone="ok" icon={CheckmarkCircle02Icon}>
              Connected
            </Badge>
            <Button size="sm" variant="secondary" onClick={() => showToast('Bucket check passed: read, write, list')}>
              Test
            </Button>
          </div>
        </Section>
      )}

      <Section title="Usage">
        <div className="rounded-[14px] bg-card p-5">
          <div className="flex items-end justify-between">
            <div>
              <div className="text-[24px] font-medium tabular-nums tracking-[-0.03em] text-ink">64 GB</div>
              <div className="eyebrow mt-1">of 100 GB managed cache</div>
            </div>
            <span className="text-[12.5px] text-muted">2.4 TB moved peer-to-peer this month, free</span>
          </div>
          <ProgressBar value={64} className="mt-4" height={8} />
        </div>
      </Section>

      <Section title="Sync">
        <Group>
          <ToggleRow title="Prefer nearby devices" description="Pull chunks from teammates on the same network first. It’s the fastest and costs nothing." value={settings.lanFirst} onChange={(v) => updateSettings({ lanFirst: v })} />
          <Row
            title="Keep deleted files"
            description="Deleted files stay in the trash, with hourly snapshots."
            control={
              <Select defaultValue="30 days" className="w-[130px]">
                <option>1 hour</option>
                <option>7 days</option>
                <option>30 days</option>
              </Select>
            }
          />
        </Group>
      </Section>
    </>
  )
}

const MCP_TOOLS = [
  ['drive_search', 'Find files and matching lines'],
  ['drive_read_slice', 'Read only the part of a file it needs'],
  ['drive_write', 'Write a file'],
  ['drive_patch', 'Edit part of a file'],
  ['drive_branch', 'Work on a safe copy'],
  ['drive_status', 'Check drive and file state'],
]

function AgentsSection() {
  const { settings, updateSettings, showToast, setConnectAgentOpen, closeSettings } = useWorkspaceStore()
  return (
    <>
      <Section title="Connection">
        <div className="flex items-center gap-2 rounded-[12px] bg-ink px-4 py-3 font-mono text-[12.5px] text-[#E8E6E1]">
          <span className="flex-1">{settings.mcpEndpoint}</span>
          <button type="button" onClick={() => showToast('MCP endpoint copied')} className="flex items-center gap-1.5 font-sans text-[12px] text-[#B9B6AF] hover:text-white">
            <Icon icon={Copy01Icon} size={14} /> Copy
          </button>
        </div>
        <Button
          variant="secondary"
          size="sm"
          className="mt-3"
          onClick={() => {
            closeSettings()
            setConnectAgentOpen(true)
          }}
        >
          Connect a new agent
        </Button>
      </Section>
      <Section title="Access rules">
        <Group>
          <Row
            title="Token lifetime"
            description="Agents get short-lived tokens limited to the folders you choose."
            control={
              <Select value={settings.tokenTtl} onChange={(e) => updateSettings({ tokenTtl: e.target.value as typeof settings.tokenTtl })} className="w-[120px]">
                <option value="5m">5 minutes</option>
                <option value="1h">1 hour</option>
                <option value="8h">8 hours</option>
                <option value="24h">24 hours</option>
              </Select>
            }
          />
          <ToggleRow title="Agents work on branches" description="New agents write to a safe copy. A person approves the merge." value={settings.requireApproval} onChange={(v) => updateSettings({ requireApproval: v })} />
        </Group>
      </Section>
      <Section title="Tools agents can use" aside={<span className="text-[12px] text-muted">6 compact tools, low token cost</span>}>
        <div className="grid grid-cols-2 gap-2">
          {MCP_TOOLS.map(([name, desc]) => (
            <div key={name} className="rounded-[12px] bg-card px-3.5 py-3">
              <div className="font-mono text-[12.5px] font-medium text-ink">{name}</div>
              <div className="mt-0.5 text-[12px] text-muted">{desc}</div>
            </div>
          ))}
        </div>
      </Section>
    </>
  )
}

function GuardrailsSection() {
  const { settings, updateSettings } = useWorkspaceStore()
  return (
    <>
      <Section title="Guardrails">
        <Group>
          <ToggleRow title="Secret & PII scanner" description="Block .env keys, API keys and card or SSN numbers before sync." value={settings.secretScanner} onChange={(v) => updateSettings({ secretScanner: v })} />
          <ToggleRow title="Runaway agent circuit breaker" description="Pause a branch after 500 MB of writes in 10 minutes." value={settings.circuitBreaker} onChange={(v) => updateSettings({ circuitBreaker: v })} />
          <ToggleRow title="Planfence stale-plan alerts" description="Warn when an output was built from an outdated file." value={settings.planfenceAlerts} onChange={(v) => updateSettings({ planfenceAlerts: v })} />
          <ToggleRow title="Hide outdated files" description="Search and file lists show only current versions by default." value={settings.hideSuperseded} onChange={(v) => updateSettings({ hideSuperseded: v })} />
        </Group>
      </Section>
    </>
  )
}

function NotificationsSection() {
  const { settings, updateSettings } = useWorkspaceStore()
  return (
    <Section title="Notify me about">
      <Group>
        <ToggleRow title="Incoming drops" description="When a teammate or agent sends you a file." value={settings.notifyTransfers} onChange={(v) => updateSettings({ notifyTransfers: v })} />
        <ToggleRow title="Assignments" description="When something is assigned to you or ready for review." value={settings.notifyAssignments} onChange={(v) => updateSettings({ notifyAssignments: v })} />
        <ToggleRow title="Stale plans and conflicts" description="When work was built on old files, or two edits overlap." value={settings.notifyStale} onChange={(v) => updateSettings({ notifyStale: v })} />
      </Group>
    </Section>
  )
}

function ExperimentalSection() {
  const { settings, updateSettings } = useWorkspaceStore()
  return (
    <Section title="Try new features early">
      <Group>
        <ToggleRow title="Predictive prefetch" description="Cache the first 1 MB of search results so agents read them instantly." value={settings.predictivePrefetch} onChange={(v) => updateSettings({ predictivePrefetch: v })} />
        <Row title="Same-machine fast path" description="Local agents skip the network and read at disk speed." control={<Badge tone="lav">Soon</Badge>} />
        <Row title="Context cards" description="Attach the why, the sources and open questions to every drop." control={<Badge tone="lav">Soon</Badge>} />
      </Group>
    </Section>
  )
}

function AccountSection() {
  const { currentUser, showToast, setOnboardingOpen, closeSettings } = useWorkspaceStore()
  return (
    <>
      <Section title="Profile">
        <div className="flex items-center gap-4 rounded-[14px] bg-card p-5">
          <Avatar name={currentUser.name} initials={currentUser.initials} size={52} />
          <div className="flex-1">
            <div className="text-[15px] font-semibold text-ink">{currentUser.name}</div>
            <div className="text-[13px] text-muted">{currentUser.email}</div>
          </div>
          <Button size="sm" variant="secondary" onClick={() => showToast('Profile editor opened')}>
            Edit
          </Button>
        </div>
      </Section>
      <Section title="Infrastructure, Auth & API Keys">
        <div className="flex items-center justify-between gap-4 rounded-[14px] bg-card p-5">
          <div>
            <div className="text-[14px] font-semibold text-ink">Clerk, OIDC, Relay, Database, R2/S3 &amp; AI Keys</div>
            <div className="mt-0.5 text-[12.5px] text-muted">
              Credentials are stored in your OS keychain and tested directly from the desktop app.
            </div>
          </div>
          <Button
            size="sm"
            variant="primary"
            onClick={() => {
              closeSettings()
              setOnboardingOpen(true)
            }}
          >
            Configure &amp; Test
          </Button>
        </div>
      </Section>
      <Section title="Your devices">
        <Group>
          {[
            ['MacBook Pro (this device)', 'Online · drive mounted', ComputerIcon],
            ['Studio iMac', 'Last seen 2 h ago', ComputerIcon],
            ['Sandbox #4 (headless)', 'Online · branch task-42', ServerStack01Icon],
          ].map(([name, sub, icon]) => (
            <Row
              key={name as string}
              title={name as string}
              description={sub as string}
              control={
                <span className="flex items-center gap-3">
                  <Icon icon={icon as IconSvgElement} size={18} className="text-muted" />
                  <Button size="xs" variant="ghost" onClick={() => showToast(`Signed out ${name}`)}>
                    Sign out
                  </Button>
                </span>
              }
            />
          ))}
        </Group>
      </Section>
    </>
  )
}

function TeamSection() {
  const { teammates, setInviteOpen, closeSettings } = useWorkspaceStore()
  return (
    <Section
      title={`Members · ${teammates.length}`}
      aside={
        <Button
          size="sm"
          variant="primary"
          onClick={() => {
            closeSettings()
            setInviteOpen(true)
          }}
        >
          Invite
        </Button>
      }
    >
      <Group>
        {teammates.map((t) => (
          <div key={t.id} className="flex items-center gap-3 py-3">
            <Avatar name={t.name} initials={t.initials} size={32} online={t.online} />
            <div className="flex-1">
              <div className="text-[13.5px] font-medium text-ink">{t.name}</div>
              <div className="text-[12px] text-muted">
                {t.role} · {t.email}
              </div>
            </div>
            <Select defaultValue={t.id === 'tm-maya' ? 'Admin' : 'Member'} className="w-[120px]" disabled={t.id === 'tm-maya'}>
              <option>Admin</option>
              <option>Member</option>
              <option>Guest</option>
            </Select>
          </div>
        ))}
      </Group>
      <p className="mt-3 text-[12.5px] text-muted">AI agents don’t take a seat. Connect as many as you like.</p>
    </Section>
  )
}

const PLANS = [
  { name: 'Free', price: '$0', per: '/month', points: ['Up to 3 people', 'Unlimited P2P transfers', '5 GB cloud cache', '7-day history'] },
  { name: 'Pro', price: '$15', per: '/user/month', points: ['Your own S3 / R2', '100 GB managed cache', 'Agent branches', 'Secret guardrails'] },
  { name: 'Team', price: '$35', per: '/user/month', points: ['Everything in Pro', 'Planfence and approvals', 'Department roles, SSO', '1 TB+ shared pool'] },
]

function BillingSection() {
  const { showToast } = useWorkspaceStore()
  return (
    <>
      <Section title="Your plan">
        <div className="grid grid-cols-3 gap-3">
          {PLANS.map((p) => {
            const current = p.name === 'Team'
            return (
              <div key={p.name} className={cn('rounded-[14px] p-4 ring-1 ring-inset', current ? 'bg-lav-bg/60 ring-2 ring-lav-line' : 'bg-card ring-line')}>
                <div className="flex items-center justify-between">
                  <span className="text-[14px] font-semibold text-ink">{p.name}</span>
                  {current && <Badge tone="lav">Current</Badge>}
                </div>
                <div className="mt-2">
                  <span className="text-[24px] font-medium tracking-[-0.03em] text-ink">{p.price}</span>
                  <span className="text-[12px] text-muted">{p.per}</span>
                </div>
                <ul className="mt-3 space-y-1.5">
                  {p.points.map((pt) => (
                    <li key={pt} className="flex items-center gap-2 text-[12.5px] text-ink-2">
                      <Icon icon={Tick02Icon} size={13} className="text-ok-ink" /> {pt}
                    </li>
                  ))}
                </ul>
                {!current && (
                  <Button size="sm" variant="secondary" block className="mt-4" onClick={() => showToast(`Plan change to ${p.name} requested`)}>
                    {p.name === 'Free' ? 'Downgrade' : 'Switch'}
                  </Button>
                )}
              </div>
            )
          })}
        </div>
        <p className="mt-3 text-[12.5px] text-muted">You pay for people and managed storage. AI agents are always free.</p>
      </Section>
      <Section title="Billing">
        <Group>
          <Row title="Next invoice" description="Dec 1 · 5 seats × $35" control={<span className="text-[14px] font-medium tabular-nums text-ink">$175.00</span>} />
          <Row title="Payment method" description="Managed in the billing portal" control={<Button size="sm" variant="secondary" onClick={() => showToast('Opening billing portal')}>Open portal</Button>} />
        </Group>
      </Section>
    </>
  )
}

function PrivacySection() {
  const { showToast } = useWorkspaceStore()
  return (
    <>
      <Section title="How your data is protected">
        <Group>
          <Row title="End-to-end encryption" description="Files are encrypted on your device. Relays and storage never see the content." control={<Badge tone="ok">On</Badge>} />
          <Row title="No training on your data" description="Your files are never used to train AI models." control={<Badge tone="ok">Guaranteed</Badge>} />
          <Row title="Immutable audit log" description="Every action by people and agents is recorded." control={<Badge tone="ok">On</Badge>} />
        </Group>
      </Section>
      <Section title="Your data">
        <Group>
          <Row title="Export workspace" description="Download all files, versions and the audit log." control={<Button size="sm" variant="secondary" onClick={() => showToast('Export started. We’ll notify you when it’s ready.')}>Export</Button>} />
          <Row title="Delete workspace" description="Permanently removes every file for every member." control={<Button size="sm" variant="danger" onClick={() => showToast('Deleting a workspace needs owner confirmation by email')}>Delete</Button>} />
        </Group>
      </Section>
    </>
  )
}

const TITLES: Record<SettingsSection, string> = {
  general: 'General',
  storage: 'Storage & Sync',
  agents: 'Agents & MCP',
  guardrails: 'Guardrails',
  notifications: 'Notifications',
  experimental: 'Experimental',
  account: 'Account',
  team: 'Team',
  billing: 'Plans and Billing',
  privacy: 'Data and Privacy',
}

export function SettingsModal() {
  const { settingsModal, closeSettings, setSettingsSection, showToast } = useWorkspaceStore()
  const section = settingsModal.section

  const body = {
    general: <GeneralSection />,
    storage: <StorageSection />,
    agents: <AgentsSection />,
    guardrails: <GuardrailsSection />,
    notifications: <NotificationsSection />,
    experimental: <ExperimentalSection />,
    account: <AccountSection />,
    team: <TeamSection />,
    billing: <BillingSection />,
    privacy: <PrivacySection />,
  }[section]

  return (
    <Modal open={settingsModal.open} onClose={closeSettings} width={1000} bare className="h-[680px]">
      <div className="flex h-full min-h-0">
        <nav className="flex w-[232px] shrink-0 flex-col bg-frame px-3 pb-4 pt-6">
          {NAV.map((g, gi) => (
            <div key={g.group} className={cn(gi > 0 && 'mt-4 border-t border-line pt-4')}>
              <div className="eyebrow mb-2 px-3 !text-[10.5px] !text-ink-2">{g.group}</div>
              {g.items.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setSettingsSection(item.id)}
                  className={cn(
                    'flex h-9 w-full items-center gap-3 rounded-[9px] px-3 text-left text-[14px] transition-colors',
                    section === item.id ? 'bg-pill font-medium text-ink' : 'text-ink-2 hover:bg-pill/60 hover:text-ink'
                  )}
                >
                  <Icon icon={item.icon} size={18} />
                  {item.label}
                </button>
              ))}
            </div>
          ))}
          <div className="flex-1" />
          <div className="flex items-center justify-between px-3 text-[12px] text-muted">
            <span>AgentDrop v0.4.2</span>
            <Icon icon={CheckmarkCircle02Icon} size={15} className="text-ok-dot" />
          </div>
        </nav>

        <div className="flex min-w-0 flex-1 flex-col">
          <div className="flex items-start justify-between px-10 pb-2 pt-8">
            <h2 className="font-serif text-[34px] font-normal leading-none tracking-[-0.02em] text-ink">{TITLES[section]}</h2>
            <IconButton icon={Cancel01Icon} label="Close settings" onClick={closeSettings} className="-mr-3 -mt-2" />
          </div>
          <div className="scroll-thin min-h-0 flex-1 overflow-y-auto px-10 pb-4 pt-5">{body}</div>
          <div className="flex items-center justify-between border-t border-line px-10 py-4">
            <span className="text-[12.5px] text-muted">Changes apply right away.</span>
            <Button
              variant="primary"
              size="lg"
              onClick={() => {
                closeSettings()
                showToast('Settings saved')
              }}
            >
              Save and close
            </Button>
          </div>
        </div>
      </div>
    </Modal>
  )
}
