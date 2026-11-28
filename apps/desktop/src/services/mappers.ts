import {
  ActorType,
  AssignmentStatus as ProtoAssignmentStatus,
  BranchStatus as ProtoBranchStatus,
  FileKind as ProtoFileKind,
  FileStatus as ProtoFileStatus,
  FolderRole as ProtoFolderRole,
  FolderStorage,
  StorageTier as ProtoStorageTier,
  TransferDirection,
  TransferSourceKind,
  type ActivityEvent as ProtoActivityEvent,
  type Agent as ProtoAgent,
  type AppSettings as ProtoAppSettings,
  type Assignment as ProtoAssignment,
  type AuditEvent as ProtoAuditEvent,
  type Branch as ProtoBranch,
  type DriveFile as ProtoDriveFile,
  type Member as ProtoMember,
  type Notification as ProtoNotification,
  type SearchHit as ProtoSearchHit,
  type SharedFolder as ProtoSharedFolder,
  type Transfer as ProtoTransfer,
} from '../gen/agentdrop/v1/common_pb'
import type {
  ActivityEvent,
  AgentItem,
  AppSettings,
  AssignmentItem,
  AssignmentStatus,
  AuditEvent,
  BranchItem,
  BranchStatus,
  DriveItem,
  FileKind,
  FileStatus,
  FolderRole,
  NotificationItem,
  SearchHit,
  SharedFolder,
  StorageTier,
  TeammateItem,
  TransferItem,
  TransferSource,
} from '../types/workspace'

export function formatBytes(bytes: bigint | number): string {
  const n = Number(bytes)
  if (!Number.isFinite(n) || n <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let val = n
  let idx = 0
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024
    idx += 1
  }
  return idx === 0 ? `${Math.round(val)} B` : `${val.toFixed(1)} ${units[idx]}`
}

export function formatRelativeTime(ms: bigint | number): string {
  const t = Number(ms)
  if (!Number.isFinite(t) || t <= 0) return 'Just now'
  const diffSec = Math.max(0, Math.floor((Date.now() - t) / 1000))
  if (diffSec < 60) return 'Just now'
  const min = Math.floor(diffSec / 60)
  if (min < 60) return `${min} min ago`
  const hr = Math.floor(min / 60)
  if (hr < 24) return `${hr} h ago`
  const day = Math.floor(hr / 24)
  return `${day} d ago`
}

export function formatDuration(seconds: bigint | number): string {
  const s = Number(seconds)
  if (!Number.isFinite(s) || s <= 0) return 'Done'
  if (s < 60) return `${Math.round(s)}s`
  const m = Math.floor(s / 60)
  const rem = Math.round(s % 60)
  return `${m}m ${rem}s`
}

export function mapFileKind(k: ProtoFileKind): FileKind {
  switch (k) {
    case ProtoFileKind.FOLDER:
      return 'folder'
    case ProtoFileKind.MARKDOWN:
      return 'markdown'
    case ProtoFileKind.DECK:
      return 'deck'
    case ProtoFileKind.VIDEO:
      return 'video'
    case ProtoFileKind.CSV:
      return 'csv'
    case ProtoFileKind.PDF:
      return 'pdf'
    default:
      return 'code'
  }
}

export function mapFileStatus(s: ProtoFileStatus): FileStatus {
  switch (s) {
    case ProtoFileStatus.ON_DEMAND:
      return 'On demand'
    case ProtoFileStatus.NEEDS_REVIEW:
    case ProtoFileStatus.CONFLICT:
      return 'Needs review'
    case ProtoFileStatus.SUPERSEDED:
      return 'Superseded'
    default:
      return 'Current'
  }
}

export function mapFolderRole(r: ProtoFolderRole): FolderRole {
  switch (r) {
    case ProtoFolderRole.OWNER:
      return 'Owner'
    case ProtoFolderRole.SCOPED_ACCESS:
      return 'Scoped access'
    case ProtoFolderRole.READ_ONLY:
      return 'Read only'
    default:
      return 'Can edit'
  }
}

export function mapFolder(f: ProtoSharedFolder): SharedFolder {
  return {
    id: f.id,
    name: f.name,
    owner: f.owner,
    storage: f.storage === FolderStorage.OFFLINE ? 'Available offline' : 'On demand',
    encrypted: f.encrypted,
    description: f.description,
    access: f.access.map((a) => ({
      id: a.id,
      name: a.name,
      type: a.type === ActorType.AGENT ? 'agent' : 'human',
      initials: a.initials,
      role: mapFolderRole(a.role),
    })),
  }
}

export function mapDriveFile(f: ProtoDriveFile): DriveItem {
  return {
    id: f.id,
    folderId: f.folderId,
    name: f.name,
    kind: mapFileKind(f.kind),
    owner: f.owner,
    status: mapFileStatus(f.status),
    size: formatBytes(f.sizeBytes),
    updatedAt: formatRelativeTime(f.updatedAtMs),
    assignedToId: f.assignedToId || undefined,
    sourceDependencies: f.sourceDependencies.map((d) => ({
      id: d.id,
      name: d.name,
      status: d.status === 'Updated since this draft' ? 'Updated since this draft' : 'Current',
    })),
    sourceChangedWarning: f.sourceChangedWarning || undefined,
    versions: f.versions.map((v) => ({
      version: v.version,
      timestamp: formatRelativeTime(v.createdAtMs),
      author: v.author,
      authorType: v.authorType === ActorType.AGENT ? 'agent' : 'human',
      note: v.note,
    })),
  }
}

function mapSourceKind(k: TransferSourceKind): TransferSource {
  switch (k) {
    case TransferSourceKind.LAN_PEER:
      return 'LAN peer'
    case TransferSourceKind.WAN_PEER:
      return 'WAN peer'
    case TransferSourceKind.S3_R2:
      return 'S3 / R2'
    default:
      return 'Relay'
  }
}

export function mapTransfer(t: ProtoTransfer): TransferItem {
  return {
    id: t.id,
    fileName: t.fileName || 'Transfer',
    folderPath: t.folderPath || '',
    kind: mapFileKind(t.kind),
    from: t.from || 'Peer',
    direction: t.direction === TransferDirection.OUTGOING ? 'outgoing' : 'incoming',
    connection: t.directP2p ? 'Direct P2P' : 'Cloud fallback',
    progress: Math.round(t.progress),
    speed: `${formatBytes(t.bytesPerSec)}/s`,
    size: formatBytes(t.bytesTotal),
    eta: formatDuration(t.etaSeconds),
    paused: t.paused,
    completedAt: t.completedAtMs ? formatRelativeTime(t.completedAtMs) : undefined,
    chunks: t.chunks || undefined,
    sources: t.sources.map((s) => ({
      source: mapSourceKind(s.source),
      label: s.label,
      share: s.share,
    })),
  }
}

function mapAssignmentStatus(s: ProtoAssignmentStatus): AssignmentStatus {
  switch (s) {
    case ProtoAssignmentStatus.NEEDS_REVIEW:
      return 'Needs review'
    case ProtoAssignmentStatus.APPROVED:
      return 'Approved'
    default:
      return 'In progress'
  }
}

export function mapAssignment(a: ProtoAssignment): AssignmentItem {
  return {
    id: a.id,
    fileName: a.fileName || a.targetId,
    fileId: a.targetId,
    folderId: a.folderId,
    folderPath: a.folderPath,
    kind: mapFileKind(a.kind),
    assignedBy: a.assignedBy,
    assignedToId: a.assignedToId,
    status: mapAssignmentStatus(a.status),
    instructions: a.instructions,
    sourceChangedWarning: a.sourceChangedWarning || undefined,
    updatedAt: formatRelativeTime(a.updatedAtMs),
    due: a.dueAtMs ? formatRelativeTime(a.dueAtMs) : undefined,
  }
}

function mapBranchStatus(s: ProtoBranchStatus): BranchStatus {
  switch (s) {
    case ProtoBranchStatus.RUNNING:
      return 'Running'
    case ProtoBranchStatus.CONFLICT:
      return 'Conflict'
    case ProtoBranchStatus.MERGED:
      return 'Merged'
    case ProtoBranchStatus.DISCARDED:
      return 'Discarded'
    default:
      return 'Ready for review'
  }
}

export function mapBranch(b: ProtoBranch): BranchItem {
  return {
    id: b.id,
    name: b.name,
    agentId: b.agentId,
    task: b.task,
    status: mapBranchStatus(b.status),
    createdAt: formatRelativeTime(b.createdAtMs),
    baseFolder: b.baseFolder,
    changes: b.changes.map((c) => ({
      path: c.path,
      change: c.change === 'added' || c.change === 'deleted' ? c.change : 'modified',
      additions: c.additions,
      deletions: c.deletions,
    })),
    preview: {
      path: b.previewPath,
      lines: b.previewLines.map((l) => ({
        type: l.type === 'add' || l.type === 'remove' ? l.type : 'context',
        text: l.text,
      })),
    },
    staleWarning: b.staleWarning || undefined,
    conflictWith: b.conflictWith || undefined,
    writtenMB: Number(b.writtenMb.toFixed(2)),
  }
}

export function mapAgent(a: ProtoAgent): AgentItem {
  return {
    id: a.id,
    name: a.name,
    handle: a.handle,
    tool: (a.tool as AgentItem['tool']) || 'Custom',
    connection: a.connection === 'Cloud' ? 'Cloud' : 'Local',
    protocol: a.protocol || 'MCP',
    status: a.status === 'Working' ? 'Working' : 'Idle',
    currentAssignment: a.currentAssignment || undefined,
    tokensSaved: a.tokensSaved || undefined,
    lastSeen: formatRelativeTime(a.lastSeenMs),
    folderAccess: a.folderAccess.map((s) => ({
      path: s.path,
      permission: (s.permission as AgentItem['folderAccess'][number]['permission']) || 'Read',
    })),
  }
}

export function mapMember(m: ProtoMember): TeammateItem {
  return {
    id: m.userId,
    name: m.name,
    initials: m.initials,
    role: m.workspaceRole,
    email: m.email || undefined,
    online: m.online,
  }
}

export function mapAudit(a: ProtoAuditEvent): AuditEvent {
  return {
    id: a.id,
    timestamp: new Date(Number(a.timestampMs)).toLocaleTimeString(),
    actorName: a.actorName,
    actorType: a.actorType === ActorType.AGENT ? 'agent' : 'human',
    action: (a.action as AuditEvent['action']) || 'write',
    path: a.path,
    versionHash: a.versionHash,
    detail: a.detail || undefined,
  }
}

export function mapActivity(a: ProtoActivityEvent): ActivityEvent {
  return {
    id: a.id,
    actorName: a.actorName,
    actorType: a.actorType === ActorType.AGENT ? 'agent' : 'human',
    action: a.action,
    target: a.target,
    timestamp: formatRelativeTime(a.timestampMs),
    size: formatBytes(a.sizeBytes),
  }
}

export function mapNotification(n: ProtoNotification): NotificationItem {
  return {
    id: n.id,
    title: n.title,
    body: n.body,
    time: formatRelativeTime(n.createdAtMs),
    tone: n.tone === 'warn' || n.tone === 'ok' ? n.tone : 'info',
    unread: n.unread,
    to: n.link || undefined,
  }
}

export function mapSearchHit(h: ProtoSearchHit): SearchHit {
  return {
    id: h.id,
    fileName: h.fileName,
    path: h.path,
    kind: mapFileKind(h.kind),
    line: h.line,
    snippet: h.snippet,
    match: h.match,
    status: mapFileStatus(h.status),
  }
}

function mapStorageTier(t: ProtoStorageTier): StorageTier {
  switch (t) {
    case ProtoStorageTier.BYO:
      return 'byo'
    case ProtoStorageTier.MANAGED:
      return 'managed'
    default:
      return 'local'
  }
}

export function mapSettings(s: ProtoAppSettings): AppSettings {
  return {
    launchAtLogin: s.launchAtLogin,
    showTrayHud: s.showTrayHud,
    mountPath: s.mountPath,
    autoMount: s.autoMount,
    storageTier: mapStorageTier(s.storageTier),
    bucket: s.bucket,
    secretScanner: s.secretScanner,
    circuitBreaker: s.circuitBreaker,
    planfenceAlerts: s.planfenceAlerts,
    predictivePrefetch: s.predictivePrefetch,
    hideSuperseded: s.hideSuperseded,
    requireApproval: s.requireApproval,
    mcpEndpoint: s.mcpEndpoint,
    tokenTtl: (s.tokenTtl as AppSettings['tokenTtl']) || '8h',
    notifyTransfers: s.notifyTransfers,
    notifyAssignments: s.notifyAssignments,
    notifyStale: s.notifyStale,
    lanFirst: s.lanFirst,
  }
}
