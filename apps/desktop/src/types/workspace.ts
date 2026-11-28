export type FileKind = 'folder' | 'markdown' | 'deck' | 'video' | 'csv' | 'pdf' | 'code'

export type FileStatus = 'Current' | 'On demand' | 'Needs review' | 'Superseded'

export interface SourceDependency {
  id: string
  name: string
  status: 'Current' | 'Updated since this draft'
}

export interface FileVersion {
  version: string
  timestamp: string
  author: string
  authorType: 'human' | 'agent'
  note: string
}

export interface DriveItem {
  id: string
  folderId: string
  name: string
  kind: FileKind
  owner: string
  status: FileStatus
  size: string
  updatedAt: string
  assignedToId?: string
  sourceDependencies?: SourceDependency[]
  sourceChangedWarning?: string
  versions?: FileVersion[]
}

export type FolderRole = 'Owner' | 'Can edit' | 'Scoped access' | 'Read only'

export interface FolderAccessEntry {
  id: string
  name: string
  type: 'human' | 'agent'
  initials?: string
  role: FolderRole
}

export interface SharedFolder {
  id: string
  name: string
  owner: string
  storage: 'On demand' | 'Available offline'
  encrypted: boolean
  description: string
  access: FolderAccessEntry[]
}

export type TransferSource = 'LAN peer' | 'WAN peer' | 'S3 / R2' | 'Relay'

export interface TransferItem {
  id: string
  fileName: string
  folderPath: string
  kind: FileKind
  from: string
  direction: 'incoming' | 'outgoing'
  connection: 'Direct P2P' | 'Cloud fallback'
  progress: number
  speed: string
  size: string
  eta: string
  paused: boolean
  completedAt?: string
  chunks?: number
  sources?: Array<{ source: TransferSource; label: string; share: number }>
}

export type AssignmentStatus = 'Needs review' | 'In progress' | 'Approved'

export interface AssignmentItem {
  id: string
  fileName: string
  fileId: string
  folderId: string
  folderPath: string
  kind: FileKind
  assignedBy: string
  assignedToId: string
  status: AssignmentStatus
  instructions: string
  sourceChangedWarning?: string
  updatedAt: string
  due?: string
}

export interface AgentItem {
  id: string
  name: string
  handle: string
  tool: 'Claude Code' | 'Cursor' | 'Codex' | 'Custom' | 'Sandbox'
  connection: 'Local' | 'Cloud'
  protocol: string
  status: 'Working' | 'Idle'
  currentAssignment?: string
  tokensSaved?: string
  lastSeen: string
  folderAccess: Array<{
    path: string
    permission: 'Read' | 'Append' | 'Write' | 'Branch only'
  }>
}

export interface TeammateItem {
  id: string
  name: string
  initials: string
  role: string
  email?: string
  online?: boolean
}

export interface ActivityEvent {
  id: string
  actorName: string
  actorType: 'human' | 'agent'
  action: string
  target: string
  timestamp: string
  size: string
}

export interface TransferChartPoint {
  time: string
  directP2P: number
  cloudFallback: number
}

export type BranchStatus = 'Ready for review' | 'Running' | 'Conflict' | 'Merged' | 'Discarded'

export interface BranchChange {
  path: string
  change: 'added' | 'modified' | 'deleted'
  additions: number
  deletions: number
}

export interface DiffLine {
  type: 'context' | 'add' | 'remove'
  text: string
}

export interface BranchItem {
  id: string
  name: string
  agentId: string
  task: string
  status: BranchStatus
  createdAt: string
  baseFolder: string
  changes: BranchChange[]
  preview: { path: string; lines: DiffLine[] }
  staleWarning?: string
  conflictWith?: string
  writtenMB: number
}

export interface AuditEvent {
  id: string
  timestamp: string
  actorName: string
  actorType: 'human' | 'agent'
  action: 'read' | 'write' | 'merge' | 'assign' | 'token' | 'blocked' | 'delete' | 'share'
  path: string
  versionHash: string
  detail?: string
}

export interface SearchHit {
  id: string
  fileName: string
  path: string
  kind: FileKind
  line: number
  snippet: string
  match: string
  status: FileStatus
}

export interface NotificationItem {
  id: string
  title: string
  body: string
  time: string
  tone: 'info' | 'warn' | 'ok'
  unread: boolean
  to?: string
}

export type StorageTier = 'local' | 'byo' | 'managed'

export type SettingsSection =
  | 'general'
  | 'storage'
  | 'agents'
  | 'guardrails'
  | 'notifications'
  | 'experimental'
  | 'account'
  | 'team'
  | 'billing'
  | 'privacy'

export interface AppSettings {
  launchAtLogin: boolean
  showTrayHud: boolean
  mountPath: string
  autoMount: boolean
  storageTier: StorageTier
  bucket: string
  secretScanner: boolean
  circuitBreaker: boolean
  planfenceAlerts: boolean
  predictivePrefetch: boolean
  hideSuperseded: boolean
  requireApproval: boolean
  mcpEndpoint: string
  tokenTtl: '5m' | '1h' | '8h' | '24h'
  notifyTransfers: boolean
  notifyAssignments: boolean
  notifyStale: boolean
  lanFirst: boolean
}

export interface DocPresence {
  id: string
  name: string
  type: 'human' | 'agent'
  activity: string
}

export interface DocHistoryEntry {
  id: string
  who: string
  type: 'human' | 'agent'
  note: string
  time: string
}

export interface DocItem {
  id: string
  title: string
  folderId: string
  /** Markdown source. Becomes a Yjs document in phase 1 (docs/Tech/Docs-Plan.md). */
  content: string
  updatedAt: string
  updatedBy: string
  presence: DocPresence[]
  history: DocHistoryEntry[]
  conflictOf?: string
}
