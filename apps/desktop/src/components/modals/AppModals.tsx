import {
  CloudIcon,
  CloudUploadIcon,
  ComputerIcon,
  Copy01Icon,
  Delete02Icon,
  LockIcon,
  Mail01Icon,
  Tick02Icon,
} from '@hugeicons/core-free-icons'
import { useState } from 'react'
import { cn } from '../../lib/cn'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import type { AgentItem } from '../../types/workspace'
import { AssignForm } from '../assign/AssignForm'
import { AgentAvatar, Badge, Button, Field, FileIcon, Icon, Input, Modal, Select, Textarea } from '../ui'

/* --------------------------------- Assign --------------------------------- */

export function AssignFileModal() {
  const { assignModal, closeAssignModal, assignFile } = useWorkspaceStore()
  return (
    <Modal open={assignModal.open} onClose={closeAssignModal} title="Assign file" subtitle="Hand it to a teammate or an agent, with a note on what to do." width={540}>
      <div className="mb-5 flex items-center gap-3 rounded-[12px] bg-card px-4 py-3 ring-1 ring-inset ring-line">
        <FileIcon kind={assignModal.kind ?? 'markdown'} size={38} />
        <div className="min-w-0">
          <div className="truncate text-[14px] font-medium text-ink">{assignModal.fileName}</div>
          <div className="truncate text-[12.5px] text-muted">{assignModal.folderPath}</div>
        </div>
      </div>
      <AssignForm key={assignModal.fileName} submitLabel="Assign file" onCancel={closeAssignModal} onSubmit={(id, note, status) => assignFile(id, note, status)} />
    </Modal>
  )
}

/* ---------------------------------- Drop ---------------------------------- */

const SAMPLE_FILES = [
  { name: 'Q4_Pricing_Sheet.csv', size: '8.4 MB' },
  { name: 'Hero_Cut_v2.mov', size: '3.2 GB' },
  { name: 'Press_Release.md', size: '18 KB' },
]

export function DropFilesModal() {
  const { dropModal, closeDropModal, folders, dropMockFile, settings } = useWorkspaceStore()
  const [folderId, setFolderId] = useState(dropModal.folderId ?? folders[0]?.id ?? 'marketing')
  const [picked, setPicked] = useState<typeof SAMPLE_FILES>([])
  const [dragging, setDragging] = useState(false)
  const target = dropModal.folderId ?? folderId

  const addSample = () => {
    const next = SAMPLE_FILES.find((s) => !picked.some((p) => p.name === s.name))
    if (next) setPicked((p) => [...p, next])
  }

  return (
    <Modal
      open={dropModal.open}
      onClose={() => {
        setPicked([])
        closeDropModal()
      }}
      title="Drop files"
      subtitle="They stream straight to everyone in the folder, peer-to-peer."
      width={560}
      footer={
        <>
          <Button variant="secondary" onClick={closeDropModal}>
            Cancel
          </Button>
          <Button
            variant="primary"
            disabled={picked.length === 0}
            onClick={() => {
              picked.forEach((p) => dropMockFile(target, p.name, p.size))
              setPicked([])
            }}
          >
            Send {picked.length > 0 ? `${picked.length} ${picked.length === 1 ? 'file' : 'files'}` : ''}
          </Button>
        </>
      }
    >
      <button
        type="button"
        onClick={addSample}
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          e.preventDefault()
          setDragging(false)
          const dropped = Array.from(e.dataTransfer.files).map((f) => ({ name: f.name, size: `${(f.size / 1e6).toFixed(1)} MB` }))
          setPicked((p) => [...p, ...dropped])
        }}
        className={cn(
          'flex w-full flex-col items-center justify-center rounded-[16px] border-2 border-dashed px-6 py-9 text-center transition-colors',
          dragging ? 'border-brand-500 bg-brand-50' : 'border-line-strong bg-card hover:border-brand-300'
        )}
      >
        <span className="mb-3 grid h-12 w-12 place-items-center rounded-[14px] bg-white text-brand-600 ring-1 ring-line">
          <Icon icon={CloudUploadIcon} size={24} />
        </span>
        <span className="text-[14.5px] font-medium text-ink">Drag files here, or click to choose</span>
        <span className="mt-1 text-[12.5px] text-muted">Any size. Big files stream in parallel chunks.</span>
      </button>

      {picked.length > 0 && (
        <ul className="mt-4 divide-y divide-line rounded-[12px] ring-1 ring-line">
          {picked.map((p) => (
            <li key={p.name} className="flex items-center gap-3 px-3.5 py-2.5">
              <FileIcon kind={p.name.endsWith('.csv') ? 'csv' : p.name.endsWith('.mov') ? 'video' : 'markdown'} size={28} />
              <span className="flex-1 truncate text-[13.5px] text-ink">{p.name}</span>
              <span className="text-[12px] text-muted">{p.size}</span>
              <button type="button" aria-label={`Remove ${p.name}`} onClick={() => setPicked((x) => x.filter((y) => y.name !== p.name))} className="text-faint hover:text-bad-ink">
                <Icon icon={Delete02Icon} size={15} />
              </button>
            </li>
          ))}
        </ul>
      )}

      {!dropModal.folderId && (
        <div className="mt-4">
          <Field label="Send to folder">
            <Select value={folderId} onChange={(e) => setFolderId(e.target.value)} className="w-full">
              {folders.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </Select>
          </Field>
        </div>
      )}

      <div className="mt-4 flex items-center gap-2 text-[12.5px] text-muted">
        <Icon icon={LockIcon} size={14} />
        Encrypted before it leaves this device.{settings.secretScanner && ' Secrets are scanned first.'}
      </div>
    </Modal>
  )
}

/* --------------------------------- Invite --------------------------------- */

export function InviteTeamModal() {
  const { inviteOpen, setInviteOpen, inviteTeammates, showToast } = useWorkspaceStore()
  const [emails, setEmails] = useState('')
  const [role, setRole] = useState('Member')
  const list = emails
    .split(/[\s,;]+/)
    .map((e) => e.trim())
    .filter((e) => /.+@.+\..+/.test(e))

  return (
    <Modal
      open={inviteOpen}
      onClose={() => setInviteOpen(false)}
      title="Invite your team"
      subtitle="People pay per seat. AI agents are always free."
      width={500}
      footer={
        <>
          <Button variant="secondary" icon={Copy01Icon} onClick={() => showToast('Invite link copied')}>
            Copy invite link
          </Button>
          <div className="flex-1" />
          <Button
            variant="primary"
            icon={Mail01Icon}
            disabled={list.length === 0}
            onClick={() => {
              inviteTeammates(list, role)
              setEmails('')
            }}
          >
            Send {list.length > 0 ? list.length : ''} invite{list.length === 1 ? '' : 's'}
          </Button>
        </>
      }
    >
      <Field label="Email addresses" hint="Separate with commas or spaces.">
        <Textarea value={emails} onChange={(e) => setEmails(e.target.value)} placeholder="priya@studionorth.co, leo@studionorth.co" />
      </Field>
      {list.length > 0 && (
        <div className="mt-3 flex flex-wrap gap-1.5">
          {list.map((e) => (
            <Badge key={e} tone="brand">
              {e}
            </Badge>
          ))}
        </div>
      )}
      <div className="mt-4">
        <Field label="Role">
          <Select value={role} onChange={(e) => setRole(e.target.value)} className="w-full">
            <option>Member</option>
            <option>Admin</option>
            <option>Guest</option>
          </Select>
        </Field>
      </div>
    </Modal>
  )
}

/* ------------------------------ Connect agent ----------------------------- */

const TOOLS: Array<{ tool: AgentItem['tool']; connection: 'Local' | 'Cloud'; blurb: string }> = [
  { tool: 'Claude Code', connection: 'Local', blurb: 'Terminal agent on this machine' },
  { tool: 'Cursor', connection: 'Local', blurb: 'Editor agent on this machine' },
  { tool: 'Codex', connection: 'Local', blurb: 'Coding agent on this machine' },
  { tool: 'Sandbox', connection: 'Cloud', blurb: 'E2B, Modal or Docker, headless' },
  { tool: 'Custom', connection: 'Cloud', blurb: 'Your own script over MCP or REST' },
]

export function ConnectAgentModal() {
  const { connectAgentOpen, setConnectAgentOpen, connectAgent, folders, settings, showToast } = useWorkspaceStore()
  const [step, setStep] = useState<1 | 2>(1)
  const [tool, setTool] = useState(TOOLS[0])
  const [name, setName] = useState('Research Agent')
  const [folder, setFolder] = useState(folders[0]?.name ?? 'Marketing')
  const [permission, setPermission] = useState<AgentItem['folderAccess'][number]['permission']>('Branch only')

  const snippet =
    tool.connection === 'Local'
      ? `{\n  "mcpServers": {\n    "agentdrop": { "url": "${settings.mcpEndpoint}" }\n  }\n}`
      : `agentdropd --headless \\\n  --token <scoped-token> \\\n  --folder "${folder}" --mount /workspace/drive`

  const close = () => {
    setConnectAgentOpen(false)
    setStep(1)
  }

  return (
    <Modal
      open={connectAgentOpen}
      onClose={close}
      title="Connect an agent"
      subtitle={step === 1 ? 'Step 1 of 2 · Pick where the agent runs' : 'Step 2 of 2 · Choose what it can touch'}
      width={580}
      footer={
        step === 1 ? (
          <>
            <Button variant="secondary" onClick={close}>
              Cancel
            </Button>
            <Button variant="primary" onClick={() => setStep(2)}>
              Continue
            </Button>
          </>
        ) : (
          <>
            <Button variant="secondary" onClick={() => setStep(1)}>
              Back
            </Button>
            <Button
              variant="primary"
              disabled={!name.trim()}
              onClick={() => {
                connectAgent(name.trim(), tool.tool, tool.connection, folder, permission)
                setStep(1)
              }}
            >
              Connect agent
            </Button>
          </>
        )
      }
    >
      {step === 1 ? (
        <div className="grid grid-cols-2 gap-2.5">
          {TOOLS.map((t) => {
            const active = t.tool === tool.tool
            return (
              <button
                key={t.tool}
                type="button"
                onClick={() => setTool(t)}
                className={cn(
                  'relative flex items-center gap-3 rounded-[13px] p-3.5 text-left ring-1 ring-inset transition-colors',
                  active ? 'bg-lav-bg/60 ring-2 ring-lav-line' : 'bg-card ring-line hover:bg-card-hover'
                )}
              >
                <AgentAvatar size={34} />
                <span className="min-w-0 flex-1">
                  <span className="block text-[14px] font-medium text-ink">{t.tool}</span>
                  <span className="flex items-center gap-1 text-[12px] text-muted">
                    <Icon icon={t.connection === 'Local' ? ComputerIcon : CloudIcon} size={12} /> {t.blurb}
                  </span>
                </span>
                {active && <Icon icon={Tick02Icon} size={16} className="text-lav-ink" />}
              </button>
            )
          })}
        </div>
      ) : (
        <div className="space-y-4">
          <Field label="Agent name" hint={`It will appear as @${name.toLowerCase().trim().replace(/\s+/g, '-')}`}>
            <Input value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="Folder">
              <Select value={folder} onChange={(e) => setFolder(e.target.value)} className="w-full">
                {folders.map((f) => (
                  <option key={f.id}>{f.name}</option>
                ))}
              </Select>
            </Field>
            <Field label="Permission">
              <Select value={permission} onChange={(e) => setPermission(e.target.value as typeof permission)} className="w-full">
                <option>Branch only</option>
                <option>Read</option>
                <option>Append</option>
                <option>Write</option>
              </Select>
            </Field>
          </div>
          <p className="text-[12.5px] text-muted">
            {permission === 'Branch only'
              ? 'Safest: it works on its own copy and you approve every merge.'
              : permission === 'Read'
                ? 'It can read and search, but never change anything.'
                : permission === 'Append'
                  ? 'It can add rows or lines, but not edit or delete.'
                  : 'It can change files directly. Use for trusted agents only.'}{' '}
            Token expires after {settings.tokenTtl}.
          </p>
          <div>
            <div className="mb-1.5 flex items-center justify-between">
              <span className="text-[13px] font-medium text-ink">{tool.connection === 'Local' ? `Add to ${tool.tool}’s MCP config` : 'Run in your sandbox'}</span>
              <button type="button" onClick={() => showToast('Copied to clipboard')} className="flex items-center gap-1 text-[12.5px] font-medium text-brand-700 hover:underline">
                <Icon icon={Copy01Icon} size={13} /> Copy
              </button>
            </div>
            <pre className="overflow-x-auto rounded-[12px] bg-ink px-4 py-3.5 font-mono text-[12px] leading-relaxed text-[#E8E6E1]">{snippet}</pre>
          </div>
        </div>
      )}
    </Modal>
  )
}
