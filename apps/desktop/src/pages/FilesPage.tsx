import {
  Alert02Icon,
  ArrowLeft01Icon,
  ArrowRight01Icon,
  Cancel01Icon,
  CheckmarkCircle02Icon,
  Clock01Icon,
  CloudDownloadIcon,
  Folder01Icon,
  FolderOpenIcon,
  GitCompareIcon,
  HardDriveIcon,
  LockIcon,
  PlusSignIcon,
  Tick02Icon,
  UserAdd01Icon,
} from '@hugeicons/core-free-icons'
import { useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { PageHeader } from '../components/layout/Page'
import {
  ActorAvatar,
  AgentAvatar,
  Avatar,
  AvatarStack,
  Badge,
  Button,
  Callout,
  Card,
  EmptyState,
  Field,
  FileIcon,
  Icon,
  IconButton,
  Input,
  Modal,
  SearchInput,
  Segmented,
  Select,
  Switch,
  Tabs,
} from '../components/ui'
import { cn } from '../lib/cn'
import { FILE_STATUS_TONE } from '../lib/tokens'
import { useAssignee, useWorkspaceStore } from '../store/useWorkspaceStore'
import type { DriveItem, FolderRole, SharedFolder } from '../types/workspace'

/* ------------------------------ Folder index ------------------------------ */

function FolderCard({ folder, selected, onSelect, onOpen }: { folder: SharedFolder; selected: boolean; onSelect: () => void; onOpen: () => void }) {
  // Select the stable array, then filter: a filtering selector returns a new array every render and loops.
  const allFiles = useWorkspaceStore((s) => s.files)
  const files = allFiles.filter((f) => f.folderId === folder.id)
  return (
    <button
      type="button"
      onClick={onSelect}
      onDoubleClick={onOpen}
      className={cn(
        'flex flex-col rounded-[14px] p-5 text-left ring-1 ring-inset transition-colors',
        selected ? 'bg-card ring-brand-300' : 'bg-card ring-line hover:bg-card-hover'
      )}
    >
      <div className="flex items-start justify-between">
        <FileIcon kind="folder" size={44} />
        <Badge tone={folder.storage === 'Available offline' ? 'brand' : 'neutral'} icon={folder.storage === 'Available offline' ? HardDriveIcon : CloudDownloadIcon}>
          {folder.storage}
        </Badge>
      </div>
      <div className="mt-4 text-[16px] font-medium text-ink">{folder.name}</div>
      <p className="mt-1 line-clamp-2 min-h-[38px] text-[12.5px] leading-relaxed text-muted">{folder.description}</p>
      <div className="mt-4 flex items-center justify-between">
        <AvatarStack people={folder.access.map((a) => ({ name: a.name, type: a.type }))} size={24} />
        <span className="text-[12px] text-muted">{files.length} items</span>
      </div>
    </button>
  )
}

function FolderPanel({ folder, onClose }: { folder: SharedFolder; onClose: () => void }) {
  const navigate = useNavigate()
  const setFolderRole = useWorkspaceStore((s) => s.setFolderRole)
  const setInviteOpen = useWorkspaceStore((s) => s.setInviteOpen)
  const [tab, setTab] = useState<'access' | 'details'>('access')
  return (
    <div className="p-6">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <FileIcon kind="folder" size={44} />
          <div>
            <h2 className="text-[20px] font-medium tracking-[-0.02em] text-ink">{folder.name}</h2>
            <p className="text-[12.5px] text-muted">Owned by {folder.owner}</p>
          </div>
        </div>
        <IconButton icon={Cancel01Icon} label="Close" onClick={onClose} />
      </div>

      <Segmented
        className="mt-5 w-full [&>button]:flex-1 [&>button]:justify-center"
        value={tab}
        onChange={setTab}
        options={[
          { value: 'access', label: 'Access' },
          { value: 'details', label: 'Details' },
        ]}
      />

      {tab === 'access' ? (
        <div className="mt-5">
          <div className="mb-2 text-[14px] font-medium text-ink">People and agents</div>
          <div className="divide-y divide-line">
            {folder.access.map((e) => (
              <div key={e.id} className="flex items-center gap-3 py-3">
                {e.type === 'agent' ? <AgentAvatar size={32} /> : <Avatar name={e.name} initials={e.initials} size={32} />}
                <div className="min-w-0 flex-1">
                  <div className="truncate text-[13.5px] font-medium text-ink">{e.name}</div>
                  <div className="text-[12px] text-muted">{e.type === 'agent' ? 'AI agent' : 'Teammate'}</div>
                </div>
                <Select
                  aria-label={`Role for ${e.name}`}
                  value={e.role}
                  disabled={e.role === 'Owner'}
                  onChange={(ev) => setFolderRole(folder.id, e.id, ev.target.value as FolderRole)}
                  className="!h-8 w-[138px] !text-[12.5px]"
                >
                  {(['Owner', 'Can edit', 'Scoped access', 'Read only'] as FolderRole[]).map((r) => (
                    <option key={r}>{r}</option>
                  ))}
                </Select>
              </div>
            ))}
          </div>
          <Button variant="ghost" size="sm" icon={UserAdd01Icon} className="-ml-2 mt-2" onClick={() => setInviteOpen(true)}>
            Add people or agents
          </Button>
        </div>
      ) : (
        <dl className="mt-5 space-y-3 text-[13px]">
          {[
            ['Description', folder.description],
            ['Storage', folder.storage === 'On demand' ? 'On demand: files take no disk space until opened' : 'Available offline on this device'],
            ['Encryption', 'End-to-end, keys stay on members’ devices'],
            ['Local path', `~/AgentDrop/${folder.name}`],
            ['Agent access', 'Agents get short-lived tokens scoped to this folder'],
          ].map(([k, v]) => (
            <div key={k}>
              <dt className="eyebrow">{k}</dt>
              <dd className="mt-1 text-ink-2">{v}</dd>
            </div>
          ))}
        </dl>
      )}

      <div className="mt-5 flex items-center gap-2 text-[12.5px] text-muted">
        <Icon icon={LockIcon} size={14} /> End-to-end encrypted
      </div>
      <div className="mt-6 grid grid-cols-2 gap-2">
        <Button variant="primary" icon={FolderOpenIcon} onClick={() => navigate(`/files/${folder.id}`)}>
          Open folder
        </Button>
        <Button variant="secondary" icon={UserAdd01Icon} onClick={() => setInviteOpen(true)}>
          Share
        </Button>
      </div>
    </div>
  )
}

function FolderIndex() {
  const navigate = useNavigate()
  const { folders, workspace, createFolder } = useWorkspaceStore()
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | null>(folders[0]?.id ?? null)
  const [newOpen, setNewOpen] = useState(false)
  const [name, setName] = useState('')
  const shown = folders.filter((f) => f.name.toLowerCase().includes(query.toLowerCase()))
  const selected = folders.find((f) => f.id === selectedId)

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-8">
        <PageHeader
          title="Files"
          subtitle={`${folders.length} shared folders in ${workspace}. Also available as a normal folder at ~/AgentDrop.`}
          actions={
            <>
              <SearchInput value={query} onChange={setQuery} placeholder="Search folders" className="w-[240px]" />
              <Button variant="primary" icon={PlusSignIcon} onClick={() => setNewOpen(true)}>
                New folder
              </Button>
            </>
          }
        />
        <div className="grid grid-cols-2 gap-4 xl:grid-cols-3">
          {shown.map((f) => (
            <FolderCard key={f.id} folder={f} selected={f.id === selectedId} onSelect={() => setSelectedId(f.id)} onOpen={() => navigate(`/files/${f.id}`)} />
          ))}
          <button
            type="button"
            onClick={() => setNewOpen(true)}
            className="flex min-h-[200px] flex-col items-center justify-center gap-2 rounded-[14px] border-2 border-dashed border-line-strong text-muted transition-colors hover:border-brand-300 hover:text-brand-700"
          >
            <Icon icon={PlusSignIcon} size={22} />
            <span className="text-[13.5px] font-medium">New shared folder</span>
          </button>
        </div>
        {shown.length === 0 && <EmptyState icon={Folder01Icon} title="No folders match your search" />}
      </div>

      {selected && (
        <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <FolderPanel folder={selected} onClose={() => setSelectedId(null)} />
        </aside>
      )}

      <Modal
        open={newOpen}
        onClose={() => setNewOpen(false)}
        title="New shared folder"
        subtitle="Everyone you add can see it live. Agents only see what you allow."
        width={460}
        footer={
          <>
            <Button variant="secondary" onClick={() => setNewOpen(false)}>
              Cancel
            </Button>
            <Button
              variant="primary"
              disabled={!name.trim()}
              onClick={() => {
                createFolder(name.trim())
                setName('')
                setNewOpen(false)
              }}
            >
              Create folder
            </Button>
          </>
        }
      >
        <Field label="Folder name">
          <Input autoFocus value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. Product research" />
        </Field>
      </Modal>
    </div>
  )
}

/* ----------------------------- Folder explorer ---------------------------- */

function FileDetail({ file, onClose }: { file: DriveItem; onClose: () => void }) {
  const { openAssignModal, markFileCurrent, folders, showToast } = useWorkspaceStore()
  const assignee = useAssignee(file.assignedToId)
  const [tab, setTab] = useState<'details' | 'versions'>('details')
  const [compareOpen, setCompareOpen] = useState(false)
  const folder = folders.find((f) => f.id === file.folderId)

  return (
    <div className="p-6">
      <div className="flex items-start gap-3.5">
        <FileIcon kind={file.kind} size={48} />
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-[18px] font-medium tracking-[-0.02em] text-ink">{file.name}</h2>
          <div className="mt-1.5 flex items-center gap-2">
            <Badge tone={FILE_STATUS_TONE[file.status]}>{file.status}</Badge>
            <span className="text-[12px] text-muted">{file.size}</span>
          </div>
        </div>
        <IconButton icon={Cancel01Icon} label="Close" onClick={onClose} />
      </div>

      <Tabs
        className="mt-5"
        value={tab}
        onChange={setTab}
        tabs={[
          { value: 'details', label: 'Details' },
          { value: 'versions', label: 'Versions', count: file.versions?.length ?? 1 },
        ]}
      />

      {tab === 'details' ? (
        <div className="mt-5 space-y-5">
          <div>
            <div className="eyebrow mb-2">Assigned to</div>
            {assignee ? (
              <div className="flex items-center gap-2.5 rounded-[11px] bg-card px-3 py-2.5 ring-1 ring-inset ring-line">
                {assignee.type === 'agent' ? <AgentAvatar size={28} /> : <Avatar name={assignee.name} size={28} />}
                <span className="flex-1 text-[13.5px] font-medium text-ink">{assignee.name}</span>
                <Button
                  size="xs"
                  variant="ghost"
                  onClick={() => openAssignModal({ fileName: file.name, folderPath: folder?.name ?? '', fileId: file.id, folderId: file.folderId, kind: file.kind })}
                >
                  Change
                </Button>
              </div>
            ) : (
              <div className="text-[13px] text-muted">Not assigned yet</div>
            )}
          </div>

          {file.sourceDependencies && (
            <div>
              <div className="eyebrow mb-2">Built from</div>
              <div className="relative space-y-1 pl-4 before:absolute before:bottom-4 before:left-[5px] before:top-3 before:border-l before:border-dashed before:border-line-strong">
                {file.sourceDependencies.map((d) => (
                  <div key={d.id} className="relative flex items-center gap-3 rounded-[10px] px-2 py-2 hover:bg-card">
                    <span className="absolute -left-[11px] top-1/2 w-[10px] border-t border-dashed border-line-strong" />
                    <FileIcon kind="markdown" size={28} />
                    <div className="flex-1">
                      <div className="text-[13.5px] font-medium text-ink">{d.name}</div>
                      <div className={cn('text-[12px]', d.status === 'Current' ? 'text-muted' : 'text-warn-ink')}>
                        {d.status === 'Current' ? 'Up to date' : 'Updated since this draft'}
                      </div>
                    </div>
                    {d.status === 'Current' ? (
                      <Icon icon={CheckmarkCircle02Icon} size={16} className="text-ok-dot" />
                    ) : (
                      <Icon icon={Alert02Icon} size={16} className="text-warn-ink" />
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}

          {file.sourceChangedWarning && (
            <Callout tone="warn" title="Source changed">
              {file.sourceChangedWarning} Ask the author to redo it, or mark it current if the change does not matter.
            </Callout>
          )}

          <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-[13px]">
            {[
              ['Owner', file.owner],
              ['Updated', file.updatedAt],
              ['Location', `${folder?.name ?? ''}`],
              ['On this device', file.status === 'On demand' ? 'Streams when opened' : 'Downloaded'],
            ].map(([k, v]) => (
              <div key={k}>
                <dt className="eyebrow">{k}</dt>
                <dd className="mt-1 text-ink-2">{v}</dd>
              </div>
            ))}
          </dl>
        </div>
      ) : (
        <ol className="mt-5 space-y-1">
          {(file.versions ?? [{ version: 'v1 (current)', timestamp: file.updatedAt, author: file.owner, authorType: 'human' as const, note: 'First version.' }]).map((v, i) => (
            <li key={v.version} className="flex gap-3 rounded-[11px] p-2.5 hover:bg-card">
              <ActorAvatar name={v.author} type={v.authorType} size={28} />
              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-2 text-[13.5px]">
                  <span className="font-medium text-ink">{v.version}</span>
                  {i === 0 && <Badge tone="ok">Current</Badge>}
                </div>
                <div className="text-[12px] text-muted">
                  {v.author} · {v.timestamp}
                </div>
                <p className="mt-1 text-[12.5px] leading-relaxed text-ink-2">{v.note}</p>
              </div>
              {i > 0 && (
                <Button size="xs" variant="ghost" onClick={() => showToast(`Restored ${v.version} as a new version`)}>
                  Restore
                </Button>
              )}
            </li>
          ))}
        </ol>
      )}

      <div className="mt-6 grid grid-cols-2 gap-2">
        {file.sourceChangedWarning ? (
          <Button variant="secondary" icon={Tick02Icon} onClick={() => markFileCurrent(file.id)}>
            Mark current
          </Button>
        ) : (
          <Button variant="secondary" icon={GitCompareIcon} onClick={() => setCompareOpen(true)}>
            Compare versions
          </Button>
        )}
        <Button
          variant="primary"
          icon={UserAdd01Icon}
          onClick={() => openAssignModal({ fileName: file.name, folderPath: folder?.name ?? '', fileId: file.id, folderId: file.folderId, kind: file.kind })}
        >
          Assign
        </Button>
      </div>

      <Modal open={compareOpen} onClose={() => setCompareOpen(false)} title={`Compare versions`} subtitle={file.name} width={720}
        footer={<Button variant="primary" onClick={() => setCompareOpen(false)}>Done</Button>}
      >
        <div className="grid grid-cols-2 gap-3 font-mono text-[12.5px] leading-relaxed">
          {['v2', 'v3 (current)'].map((v, col) => (
            <div key={v} className="overflow-hidden rounded-[11px] ring-1 ring-line">
              <div className="border-b border-line bg-card px-3 py-2 font-sans text-[12px] font-medium text-ink-2">{v}</div>
              <div className="p-3">
                <div className="text-muted">## Messaging pillars</div>
                <div className={col === 0 ? 'bg-bad-bg text-bad-ink' : 'bg-ok-bg text-ok-ink'}>
                  {col === 0 ? '- Faster than your cloud drive' : '+ Your team and agents, one live folder'}
                </div>
                <div className="text-muted">## Timeline</div>
                <div className={col === 0 ? 'bg-bad-bg text-bad-ink' : 'bg-ok-bg text-ok-ink'}>{col === 0 ? '- Launch: Dec 2' : '+ Launch: Dec 9'}</div>
              </div>
            </div>
          ))}
        </div>
      </Modal>
    </div>
  )
}

function FolderExplorer({ folderId }: { folderId: string }) {
  const navigate = useNavigate()
  const { folders, files, openDropModal, settings, updateSettings } = useWorkspaceStore()
  const folder = folders.find((f) => f.id === folderId)
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState<'all' | 'folders' | 'docs' | 'media'>('all')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [sortAsc, setSortAsc] = useState(true)

  const items = useMemo(() => {
    return files
      .filter((f) => f.folderId === folderId)
      .filter((f) => !settings.hideSuperseded || f.status !== 'Superseded')
      .filter((f) => !query || f.name.toLowerCase().includes(query.toLowerCase()))
      .filter((f) =>
        kind === 'all' ? true : kind === 'folders' ? f.kind === 'folder' : kind === 'media' ? f.kind === 'video' || f.kind === 'deck' : !['folder', 'video', 'deck'].includes(f.kind)
      )
      .sort((a, b) => (a.kind === 'folder' ? -1 : b.kind === 'folder' ? 1 : 0) || (sortAsc ? 1 : -1) * a.name.localeCompare(b.name))
  }, [files, folderId, settings.hideSuperseded, query, kind, sortAsc])

  const selected = files.find((f) => f.id === selectedId)
  const hiddenSuperseded = files.filter((f) => f.folderId === folderId && f.status === 'Superseded').length

  if (!folder) {
    return <EmptyState icon={Folder01Icon} title="Folder not found" action={<Button onClick={() => navigate('/files')}>Back to files</Button>} />
  }

  return (
    <div className="flex h-full min-h-0">
      <div className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 pb-10 pt-6">
        <div className="mb-3 flex items-center gap-1.5 text-[13px] text-muted">
          <button type="button" onClick={() => navigate('/files')} className="flex items-center gap-1 hover:text-ink">
            <Icon icon={ArrowLeft01Icon} size={14} /> Files
          </button>
          <Icon icon={ArrowRight01Icon} size={12} />
          <span className="text-ink-2">{folder.name}</span>
        </div>
        <PageHeader
          title={
            <span className="flex items-center gap-3">
              <FileIcon kind="folder" size={36} /> {folder.name}
            </span>
          }
          subtitle={folder.description}
          actions={
            <Button variant="primary" icon={PlusSignIcon} onClick={() => openDropModal(folder.id)}>
              Drop files
            </Button>
          }
        />

        <div className="mb-4 flex flex-wrap items-center gap-3">
          <SearchInput value={query} onChange={setQuery} placeholder={`Search in ${folder.name}`} className="w-[260px]" />
          <Segmented
            size="sm"
            value={kind}
            onChange={setKind}
            options={[
              { value: 'all', label: 'All' },
              { value: 'folders', label: 'Folders' },
              { value: 'docs', label: 'Docs & data' },
              { value: 'media', label: 'Media' },
            ]}
          />
          <div className="flex-1" />
          <label className="flex items-center gap-2 text-[13px] text-ink-2">
            Hide outdated
            <Switch size="sm" label="Hide outdated files" checked={settings.hideSuperseded} onChange={(v) => updateSettings({ hideSuperseded: v })} />
          </label>
        </div>

        <div className="overflow-hidden rounded-[14px] bg-white ring-1 ring-line">
          <div className="grid grid-cols-[minmax(0,2.4fr)_1.3fr_1fr_0.7fr_1fr] gap-3 border-b border-line bg-card px-4 py-2.5 text-[12px] font-medium text-muted">
            <button type="button" onClick={() => setSortAsc((v) => !v)} className="text-left hover:text-ink">
              Name {sortAsc ? '↑' : '↓'}
            </button>
            <span>Owner</span>
            <span>Status</span>
            <span>Size</span>
            <span>Updated</span>
          </div>
          {items.map((f) => (
            <button
              key={f.id}
              type="button"
              onClick={() => (f.kind === 'folder' ? setSelectedId(f.id) : setSelectedId(f.id))}
              className={cn(
                'grid w-full grid-cols-[minmax(0,2.4fr)_1.3fr_1fr_0.7fr_1fr] items-center gap-3 border-b border-line px-4 py-3 text-left text-[13.5px] last:border-0 transition-colors',
                selectedId === f.id ? 'bg-brand-50' : 'hover:bg-panel'
              )}
            >
              <span className="flex min-w-0 items-center gap-3">
                <FileIcon kind={f.kind} size={30} />
                <span className="truncate font-medium text-ink">{f.name}</span>
                {f.sourceChangedWarning && <Icon icon={Alert02Icon} size={15} className="shrink-0 text-warn-ink" />}
              </span>
              <span className="truncate text-ink-2">{f.owner}</span>
              <span>
                <Badge tone={FILE_STATUS_TONE[f.status]}>{f.status}</Badge>
              </span>
              <span className="tabular-nums text-ink-2">{f.size}</span>
              <span className="flex items-center gap-1.5 text-muted">
                <Icon icon={Clock01Icon} size={13} />
                {f.updatedAt.replace('Today at ', '')}
              </span>
            </button>
          ))}
          {items.length === 0 && <EmptyState icon={Folder01Icon} title="No files here" body="Drop files to share them with everyone in this folder." />}
        </div>
        {settings.hideSuperseded && hiddenSuperseded > 0 && (
          <button type="button" onClick={() => updateSettings({ hideSuperseded: false })} className="mt-3 text-[12.5px] text-muted hover:text-ink">
            {hiddenSuperseded} outdated {hiddenSuperseded === 1 ? 'file is' : 'files are'} hidden. Show them
          </button>
        )}

        <Card className="mt-6" tone="outline">
          <div className="flex items-center gap-4">
            <span className="grid h-10 w-10 place-items-center rounded-[11px] bg-brand-100 text-brand-700">
              <Icon icon={HardDriveIcon} size={20} />
            </span>
            <div className="flex-1">
              <div className="text-[14px] font-medium text-ink">Also in Finder and Explorer</div>
              <div className="text-[12.5px] text-muted">~/AgentDrop/{folder.name} · big files take no disk space until you open them</div>
            </div>
            <Button variant="secondary" icon={FolderOpenIcon}>
              Reveal folder
            </Button>
          </div>
        </Card>
      </div>

      {selected && (
        <aside className="animate-fade scroll-thin w-[400px] shrink-0 overflow-y-auto border-l border-line bg-white/50">
          <FileDetail key={selected.id} file={selected} onClose={() => setSelectedId(null)} />
        </aside>
      )}
    </div>
  )
}

export function FilesPage() {
  const { folderId } = useParams()
  return folderId ? <FolderExplorer key={folderId} folderId={folderId} /> : <FolderIndex />
}
