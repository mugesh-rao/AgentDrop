import { create } from 'zustand'
import { ActorType, AssignmentStatus as ProtoAssignmentStatus, FolderRole as ProtoFolderRole } from '../gen/agentdrop/v1/common_pb'
import { getClients } from '../services/dataSource'
import type {
  ActivityEvent,
  AgentItem,
  AppSettings,
  AssignmentItem,
  AssignmentStatus,
  AuditEvent,
  BranchItem,
  DriveItem,
  FileKind,
  FolderRole,
  NotificationItem,
  SettingsSection,
  SharedFolder,
  TeammateItem,
  TransferChartPoint,
  TransferItem,
} from '../types/workspace'

export interface CurrentUser {
  id: string
  name: string
  initials: string
  role: string
  email: string
}

const DEFAULT_USER: CurrentUser = {
  id: 'usr_local',
  name: 'Local Owner',
  initials: 'LO',
  role: 'Owner',
  email: 'owner@agentdrop.local',
}

const DEFAULT_SETTINGS: AppSettings = {
  launchAtLogin: false,
  showTrayHud: true,
  mountPath: '~/AgentDrop',
  autoMount: true,
  storageTier: 'local',
  bucket: '',
  secretScanner: true,
  circuitBreaker: true,
  planfenceAlerts: true,
  predictivePrefetch: false,
  hideSuperseded: false,
  requireApproval: true,
  mcpEndpoint: 'http://127.0.0.1:3939/mcp',
  tokenTtl: '8h',
  notifyTransfers: true,
  notifyAssignments: true,
  notifyStale: true,
  lanFirst: true,
}

const EMPTY_HEATMAP: number[][] = Array.from({ length: 16 }, () => Array.from({ length: 7 }, () => 0))

interface AssignModalState {
  open: boolean
  fileName: string
  folderPath: string
  fileId?: string
  folderId?: string
  kind?: FileKind
}

interface Toast {
  id: number
  message: string
}

interface WorkspaceStore {
  currentUser: CurrentUser
  workspace: string
  workspaces: string[]
  driveMounted: boolean
  encrypted: boolean

  folders: SharedFolder[]
  files: DriveItem[]
  transfers: TransferItem[]
  assignments: AssignmentItem[]
  agents: AgentItem[]
  teammates: TeammateItem[]
  activity: ActivityEvent[]
  branches: BranchItem[]
  audit: AuditEvent[]
  notifications: NotificationItem[]
  settings: AppSettings
  syncHeatmap: number[][]
  transferChartToday: TransferChartPoint[]
  transferChartWeek: TransferChartPoint[]

  // UI state
  sidebarCollapsed: boolean
  promoDismissed: boolean
  assignModal: AssignModalState
  dropModal: { open: boolean; folderId?: string }
  settingsModal: { open: boolean; section: SettingsSection }
  inviteOpen: boolean
  connectAgentOpen: boolean
  onboardingOpen: boolean
  toast: Toast | null

  setWorkspace: (name: string) => void
  toggleDriveMounted: () => void
  toggleSidebar: () => void
  dismissPromo: () => void
  showToast: (message: string) => void
  clearToast: () => void

  openSettings: (section?: SettingsSection) => void
  closeSettings: () => void
  setSettingsSection: (section: SettingsSection) => void
  updateSettings: (patch: Partial<AppSettings>) => void

  setInviteOpen: (open: boolean) => void
  inviteTeammates: (emails: string[], role: string) => void
  setConnectAgentOpen: (open: boolean) => void
  setOnboardingOpen: (open: boolean) => void
  connectAgent: (name: string, tool: AgentItem['tool'], connection: 'Local' | 'Cloud', folderPath: string, permission: AgentItem['folderAccess'][number]['permission']) => void
  disconnectAgent: (id: string) => void

  toggleTransferPause: (id: string) => void
  cancelTransfer: (id: string) => void
  pauseAllTransfers: () => void
  resumeAllTransfers: () => void
  tickTransfers: () => void

  openAssignModal: (payload: Omit<AssignModalState, 'open'>) => void
  closeAssignModal: () => void
  assignFile: (assigneeId: string, instructions: string, status?: AssignmentStatus) => void
  updateAssignmentStatus: (id: string, status: AssignmentStatus) => void
  requestAssignmentUpdate: (id: string) => void

  openDropModal: (folderId?: string) => void
  closeDropModal: () => void
  dropMockFile: (folderId: string, fileName: string, size?: string) => void
  createFolder: (name: string) => void
  setFolderRole: (folderId: string, entryId: string, role: FolderRole) => void
  markFileCurrent: (fileId: string) => void

  mergeBranch: (id: string) => void
  discardBranch: (id: string) => void
  rebaseBranch: (id: string) => void

  markNotificationsRead: () => void
}

function kindFromName(fileName: string): FileKind {
  const lower = fileName.toLowerCase()
  if (lower.endsWith('.csv') || lower.endsWith('.jsonl') || lower.endsWith('.xlsx')) return 'csv'
  if (lower.endsWith('.mov') || lower.endsWith('.mp4')) return 'video'
  if (lower.endsWith('.pdf')) return 'pdf'
  if (lower.endsWith('.key') || lower.endsWith('.pptx')) return 'deck'
  if (/\.(ts|tsx|js|go|rs|py|sql|parquet)$/.test(lower)) return 'code'
  return 'markdown'
}

let toastSeq = 0

export const useWorkspaceStore = create<WorkspaceStore>((set, get) => ({
  currentUser: DEFAULT_USER,
  workspace: 'Studio North',
  workspaces: ['Studio North'],
  driveMounted: true,
  encrypted: true,

  folders: [],
  files: [],
  transfers: [],
  assignments: [],
  agents: [],
  teammates: [],
  activity: [],
  branches: [],
  audit: [],
  notifications: [],
  settings: DEFAULT_SETTINGS,
  syncHeatmap: EMPTY_HEATMAP,
  transferChartToday: [],
  transferChartWeek: [],

  sidebarCollapsed: false,
  promoDismissed: false,
  assignModal: { open: false, fileName: '', folderPath: '' },
  dropModal: { open: false },
  settingsModal: { open: false, section: 'general' },
  inviteOpen: false,
  connectAgentOpen: false,
  onboardingOpen: false,
  toast: null,

  setWorkspace: (workspace) => {
    set({ workspace })
    get().showToast(`Switched to ${workspace}`)
  },
  toggleDriveMounted: () => {
    const next = !get().driveMounted
    set({ driveMounted: next })
    const clients = getClients()
    if (clients) {
      void clients.settings.updateDeviceSettings({ autoMount: next }).catch(() => {
        set({ driveMounted: !next })
      })
    }
    get().showToast(next ? 'Drive mounted at ~/AgentDrop' : 'Drive unmounted')
  },
  toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
  dismissPromo: () => set({ promoDismissed: true }),
  showToast: (message) => set({ toast: { id: ++toastSeq, message } }),
  clearToast: () => set({ toast: null }),

  openSettings: (section = 'general') => set({ settingsModal: { open: true, section } }),
  closeSettings: () => set((s) => ({ settingsModal: { ...s.settingsModal, open: false } })),
  setSettingsSection: (section) => set((s) => ({ settingsModal: { ...s.settingsModal, section } })),
  updateSettings: (patch) => {
    set((s) => ({ settings: { ...s.settings, ...patch } }))
    const clients = getClients()
    if (clients) {
      void clients.settings
        .updateDeviceSettings({
          launchAtLogin: patch.launchAtLogin,
          showTrayHud: patch.showTrayHud,
          mountPath: patch.mountPath,
          autoMount: patch.autoMount,
          lanFirst: patch.lanFirst,
          predictivePrefetch: patch.predictivePrefetch,
          hideSuperseded: patch.hideSuperseded,
          notifyTransfers: patch.notifyTransfers,
          notifyAssignments: patch.notifyAssignments,
          notifyStale: patch.notifyStale,
        })
        .catch(() => {})
      if (
        patch.secretScanner !== undefined ||
        patch.circuitBreaker !== undefined ||
        patch.planfenceAlerts !== undefined ||
        patch.requireApproval !== undefined ||
        patch.tokenTtl !== undefined
      ) {
        void clients.settings
          .updateWorkspacePolicy({
            workspaceId: '',
            secretScanner: patch.secretScanner,
            circuitBreaker: patch.circuitBreaker,
            planfenceAlerts: patch.planfenceAlerts,
            requireApproval: patch.requireApproval,
            tokenTtl: patch.tokenTtl,
          })
          .catch(() => {})
      }
    }
  },

  setInviteOpen: (inviteOpen) => set({ inviteOpen }),
  inviteTeammates: (emails, role) => {
    const added: TeammateItem[] = emails.map((email, i) => {
      const name = email.split('@')[0].replace(/[._-]/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
      const initials = name
        .split(' ')
        .map((p) => p[0])
        .join('')
        .slice(0, 2)
        .toUpperCase()
      return { id: `tm-${Date.now()}-${i}`, name, initials, role, email, online: false }
    })
    set((s) => ({ teammates: [...s.teammates, ...added], inviteOpen: false }))
    const clients = getClients()
    if (clients) {
      void clients.member
        .invite({
          workspaceId: '',
          emails,
          role: role === 'Owner' ? ProtoFolderRole.OWNER : role === 'Read only' ? ProtoFolderRole.READ_ONLY : ProtoFolderRole.CAN_EDIT,
          folderIds: [],
        })
        .catch((err) => get().showToast(err instanceof Error ? err.message : 'Invite failed'))
    }
    get().showToast(`Invite sent to ${emails.length} ${emails.length === 1 ? 'person' : 'people'}`)
  },
  setConnectAgentOpen: (connectAgentOpen) => set({ connectAgentOpen }),
  setOnboardingOpen: (onboardingOpen) => set({ onboardingOpen }),
  connectAgent: (name, tool, connection, folderPath, permission) => {
    const handle = '@' + name.toLowerCase().trim().replace(/\s+/g, '-')
    set((s) => ({
      agents: [
        ...s.agents,
        {
          id: `ag-${Date.now()}`,
          name,
          handle,
          tool,
          connection,
          protocol: connection === 'Local' ? 'Connected via MCP' : 'Connected via Sandbox MCP',
          status: 'Idle',
          lastSeen: 'Just now',
          folderAccess: [{ path: folderPath, permission }],
        },
      ],
      connectAgentOpen: false,
    }))
    const clients = getClients()
    if (clients) {
      void clients.agent
        .connectAgent({
          workspaceId: '',
          name,
          tool,
          connection,
          scopes: [{ path: folderPath, permission }],
          tokenTtl: get().settings.tokenTtl,
          clientId: '',
        })
        .catch((err) => get().showToast(err instanceof Error ? err.message : 'Connect agent failed'))
    }
    get().showToast(`${name} connected. Agents are free.`)
  },
  disconnectAgent: (id) => {
    const agent = get().agents.find((a) => a.id === id)
    set((s) => ({ agents: s.agents.filter((a) => a.id !== id) }))
    const clients = getClients()
    if (clients) {
      void clients.agent.disconnect({ workspaceId: '', agentId: id }).catch(() => {})
    }
    if (agent) get().showToast(`${agent.name} disconnected and its token revoked`)
  },

  toggleTransferPause: (id) => {
    const cur = get().transfers.find((t) => t.id === id)
    set((s) => ({
      transfers: s.transfers.map((t) => (t.id === id ? { ...t, paused: !t.paused } : t)),
    }))
    const clients = getClients()
    if (clients && cur) {
      void (cur.paused
        ? clients.transfer.resume({ workspaceId: '', transferId: id })
        : clients.transfer.pause({ workspaceId: '', transferId: id })
      ).catch(() => {})
    }
  },
  cancelTransfer: (id) => {
    set((s) => ({ transfers: s.transfers.filter((t) => t.id !== id) }))
    const clients = getClients()
    if (clients) {
      void clients.transfer.cancel({ workspaceId: '', transferId: id }).catch(() => {})
    }
    get().showToast('Transfer cancelled')
  },
  pauseAllTransfers: () => {
    set((s) => ({
      transfers: s.transfers.map((t) => (t.progress < 100 ? { ...t, paused: true } : t)),
    }))
    const clients = getClients()
    if (clients) {
      void clients.transfer.pauseAll({ workspaceId: '' }).catch(() => {})
    }
  },
  resumeAllTransfers: () => {
    set((s) => ({
      transfers: s.transfers.map((t) => (t.progress < 100 ? { ...t, paused: false } : t)),
    }))
    const clients = getClients()
    if (clients) {
      void clients.transfer.resumeAll({ workspaceId: '' }).catch(() => {})
    }
  },
  tickTransfers: () =>
    set((s) => ({
      transfers: s.transfers.map((t) => {
        if (t.paused || t.progress >= 100) return t
        const next = Math.min(100, t.progress + 1)
        if (next === 100) {
          return { ...t, progress: 100, speed: '—', eta: '0s', completedAt: 'Just now' }
        }
        return { ...t, progress: next }
      }),
    })),

  openAssignModal: (payload) => set({ assignModal: { open: true, ...payload } }),
  closeAssignModal: () => set((s) => ({ assignModal: { ...s.assignModal, open: false } })),
  assignFile: (assigneeId, instructions, status = 'In progress') => {
    const { assignModal, files, assignments, agents, teammates } = get()
    const agent = agents.find((a) => a.id === assigneeId)
    const teammate = teammates.find((t) => t.id === assigneeId)
    const assigneeName = agent?.name ?? teammate?.name ?? 'Marketing Writer'

    const newAssignment: AssignmentItem = {
      id: `asg-${Date.now()}`,
      fileName: assignModal.fileName,
      fileId: assignModal.fileId ?? `file-${Date.now()}`,
      folderId: assignModal.folderId ?? 'marketing',
      folderPath: assignModal.folderPath || 'Marketing',
      kind: assignModal.kind ?? kindFromName(assignModal.fileName),
      assignedBy: get().currentUser.name,
      assignedToId: assigneeId,
      status,
      instructions: instructions.trim() || 'Review and process this file in your workspace.',
      updatedAt: 'Just now',
    }

    set({
      assignments: [newAssignment, ...assignments],
      files: assignModal.fileId
        ? files.map((f) => (f.id === assignModal.fileId ? { ...f, assignedToId: assigneeId } : f))
        : files,
      activity: [
        {
          id: `act-${Date.now()}`,
          actorName: get().currentUser.name,
          actorType: 'human',
          action: `assigned to ${assigneeName}`,
          target: assignModal.fileName,
          timestamp: 'Just now',
          size: '—',
        },
        ...get().activity,
      ],
      assignModal: { open: false, fileName: '', folderPath: '' },
    })
    const clients = getClients()
    if (clients && assignModal.fileId) {
      void clients.assignment
        .assign({
          workspaceId: '',
          targetType: 'file',
          targetId: assignModal.fileId,
          assigneeId,
          assigneeType: agent ? ActorType.AGENT : ActorType.HUMAN,
          instructions: newAssignment.instructions,
          status:
            status === 'Needs review'
              ? ProtoAssignmentStatus.NEEDS_REVIEW
              : status === 'Approved'
                ? ProtoAssignmentStatus.APPROVED
                : ProtoAssignmentStatus.IN_PROGRESS,
          dueAtMs: 0n,
          clientId: newAssignment.id,
        })
        .catch(() => {})
    }
    get().showToast(`${assignModal.fileName} assigned to ${assigneeName}`)
  },
  updateAssignmentStatus: (id, status) => {
    set((s) => ({
      assignments: s.assignments.map((a) => (a.id === id ? { ...a, status, updatedAt: 'Just now' } : a)),
    }))
    const clients = getClients()
    if (clients) {
      void clients.assignment
        .updateStatus({
          workspaceId: '',
          assignmentId: id,
          status:
            status === 'Needs review'
              ? ProtoAssignmentStatus.NEEDS_REVIEW
              : status === 'Approved'
                ? ProtoAssignmentStatus.APPROVED
                : ProtoAssignmentStatus.IN_PROGRESS,
          note: '',
        })
        .catch(() => {})
    }
    get().showToast(`Marked as ${status.toLowerCase()}`)
  },
  requestAssignmentUpdate: (id) => {
    set((s) => ({
      assignments: s.assignments.map((a) =>
        a.id === id
          ? { ...a, status: 'In progress', sourceChangedWarning: undefined, updatedAt: 'Update requested just now' }
          : a
      ),
    }))
    const clients = getClients()
    if (clients) {
      void clients.assignment.requestRedo({ workspaceId: '', assignmentId: id, note: '' }).catch(() => {})
    }
    get().showToast('Asked the assignee to redo it with the latest sources')
  },

  openDropModal: (folderId) => set({ dropModal: { open: true, folderId } }),
  closeDropModal: () => set({ dropModal: { open: false } }),
  dropMockFile: (folderId, fileName, size = '12.4 MB') => {
    const folder = get().folders.find((f) => f.id === folderId)
    const kind = kindFromName(fileName)
    const newFile: DriveItem = {
      id: `file-${Date.now()}`,
      folderId,
      name: fileName,
      kind,
      owner: get().currentUser.name,
      status: 'Current',
      size,
      updatedAt: 'Just now',
    }
    const newTransfer: TransferItem = {
      id: `tr-${Date.now()}`,
      fileName,
      folderPath: folder?.name ?? 'Shared',
      kind,
      from: get().currentUser.name,
      direction: 'outgoing',
      connection: 'Direct P2P',
      progress: 12,
      speed: '—',
      size,
      eta: '—',
      paused: false,
      chunks: 1,
      sources: [{ source: 'LAN peer', label: 'This device', share: 100 }],
    }
    set((s) => ({
      files: [newFile, ...s.files],
      transfers: [newTransfer, ...s.transfers],
      activity: [
        {
          id: `act-${Date.now()}`,
          actorName: get().currentUser.name,
          actorType: 'human',
          action: 'dropped',
          target: fileName,
          timestamp: 'Just now',
          size,
        },
        ...s.activity,
      ],
      dropModal: { open: false },
    }))
    get().showToast(`Dropping ${fileName} into ${folder?.name ?? 'Marketing'}`)
  },
  createFolder: (name) => {
    set((s) => ({
      folders: [
        ...s.folders,
        {
          id: name.toLowerCase().replace(/\s+/g, '-'),
          name,
          owner: get().currentUser.name,
          storage: 'On demand',
          encrypted: true,
          description: `Shared workspace folder for ${name}.`,
          access: [{ id: get().currentUser.id, name: get().currentUser.name, type: 'human', initials: get().currentUser.initials, role: 'Owner' }],
        },
      ],
    }))
    const clients = getClients()
    if (clients) {
      void clients.folder
        .createFolder({
          workspaceId: '',
          name,
          description: `Shared workspace folder for ${name}.`,
          storage: 1,
          clientId: '',
        })
        .catch(() => {})
    }
    get().showToast(`Folder “${name}” created`)
  },
  setFolderRole: (folderId, entryId, role) => {
    set((s) => ({
      folders: s.folders.map((f) =>
        f.id === folderId ? { ...f, access: f.access.map((e) => (e.id === entryId ? { ...e, role } : e)) } : f
      ),
    }))
    const clients = getClients()
    if (clients) {
      void clients.folder
        .setFolderRole({
          workspaceId: '',
          folderId,
          actorId: entryId,
          actorType: ActorType.HUMAN,
          role:
            role === 'Owner'
              ? ProtoFolderRole.OWNER
              : role === 'Scoped access'
                ? ProtoFolderRole.SCOPED_ACCESS
                : role === 'Read only'
                  ? ProtoFolderRole.READ_ONLY
                  : ProtoFolderRole.CAN_EDIT,
          pathPrefix: '',
        })
        .catch(() => {})
    }
  },
  markFileCurrent: (fileId) => {
    set((s) => ({
      files: s.files.map((f) =>
        f.id === fileId
          ? {
              ...f,
              status: 'Current',
              sourceChangedWarning: undefined,
              sourceDependencies: f.sourceDependencies?.map((d) => ({ ...d, status: 'Current' as const })),
            }
          : f
      ),
    }))
    const clients = getClients()
    if (clients) {
      void clients.file.markCurrent({ workspaceId: '', fileId }).catch(() => {})
    }
    get().showToast('Marked as current')
  },

  mergeBranch: (id) => {
    const br = get().branches.find((b) => b.id === id)
    set((s) => ({
      branches: s.branches.map((b) => (b.id === id ? { ...b, status: 'Merged', staleWarning: undefined } : b)),
    }))
    const clients = getClients()
    if (clients) {
      void clients.branch.merge({ workspaceId: '', branchId: id }).catch(() => {})
    }
    if (br) get().showToast(`Merged ${br.name} (${br.changes.length} files)`)
  },
  discardBranch: (id) => {
    const br = get().branches.find((b) => b.id === id)
    set((s) => ({ branches: s.branches.map((b) => (b.id === id ? { ...b, status: 'Discarded' } : b)) }))
    const clients = getClients()
    if (clients) {
      void clients.branch.discard({ workspaceId: '', branchId: id }).catch(() => {})
    }
    if (br) get().showToast(`Discarded ${br.name}. Nothing touched the main drive.`)
  },
  rebaseBranch: (id) => {
    set((s) => ({
      branches: s.branches.map((b) =>
        b.id === id ? { ...b, staleWarning: undefined, conflictWith: undefined, status: 'Ready for review' } : b
      ),
    }))
    const clients = getClients()
    if (clients) {
      void clients.branch.rebase({ workspaceId: '', branchId: id }).catch(() => {})
    }
    get().showToast('Re-ran on the latest files')
  },

  markNotificationsRead: () => {
    set((s) => ({ notifications: s.notifications.map((n) => ({ ...n, unread: false })) }))
    const clients = getClients()
    if (clients) {
      void clients.notification.markAllRead({ workspaceId: '' }).catch(() => {})
    }
  },
}))

/** Look up a person or agent by id. */
export function useAssignee(id?: string) {
  const agents = useWorkspaceStore((s) => s.agents)
  const teammates = useWorkspaceStore((s) => s.teammates)
  if (!id) return undefined
  const agent = agents.find((a) => a.id === id)
  if (agent) return { type: 'agent' as const, name: agent.name, handle: agent.handle, id }
  const tm = teammates.find((t) => t.id === id)
  if (tm) return { type: 'human' as const, name: tm.name, initials: tm.initials, id }
  return undefined
}
