import type { GetSnapshotResponse } from '../gen/agentdrop/v1/session_workspace_pb'
import type { DaemonEvent } from '../gen/agentdrop/v1/work_agents_pb'
import {
  mapActivity,
  mapAgent,
  mapAssignment,
  mapAudit,
  mapBranch,
  mapDriveFile,
  mapFolder,
  mapMember,
  mapNotification,
  mapSettings,
  mapTransfer,
} from './mappers'
import { useDocsStore } from '../store/useDocsStore'
import { useWorkspaceStore } from '../store/useWorkspaceStore'
import { formatRelativeTime } from './mappers'

function upsertById<T extends { id: string }>(list: T[], item: T, prepend = false): T[] {
  const idx = list.findIndex((x) => x.id === item.id)
  if (idx >= 0) {
    const next = list.slice()
    next[idx] = item
    return next
  }
  return prepend ? [item, ...list] : [...list, item]
}

export function applySnapshotToStore(snap: GetSnapshotResponse): void {
  const members = snap.members.map(mapMember)
  const owner = members.find((m) => m.online) ?? members[0]
  useWorkspaceStore.setState((prev) => ({
    currentUser: owner
      ? {
          id: owner.id,
          name: owner.name,
          initials: owner.initials,
          role: owner.role,
          email: owner.email ?? prev.currentUser.email,
        }
      : prev.currentUser,
    workspace: snap.workspace?.name || prev.workspace,
    folders: snap.folders.map(mapFolder),
    files: snap.files.map(mapDriveFile),
    transfers: snap.transfers.map(mapTransfer),
    assignments: snap.assignments.map(mapAssignment),
    branches: snap.branches.map(mapBranch),
    agents: snap.agents.map(mapAgent),
    teammates: members,
    notifications: snap.notifications.map(mapNotification),
    activity: snap.activity.map(mapActivity),
    settings: snap.settings ? mapSettings(snap.settings) : prev.settings,
  }))
  useDocsStore.setState((prev) => ({
    docs: snap.docs.map((d) => {
      const existing = prev.docs.find((x) => x.id === d.id)
      return {
        id: d.id,
        title: d.title,
        folderId: d.folderId,
        content: existing?.content ?? `# ${d.title}\n`,
        updatedAt: formatRelativeTime(d.updatedAtMs),
        updatedBy: d.createdBy,
        presence: existing?.presence ?? [],
        history: existing?.history ?? [],
      }
    }),
  }))
}

export function applyDaemonEventToStore(ev: DaemonEvent): void {
  const payload = ev.payload
  if (payload.case === 'upsert') {
    const u = payload.value
    const d = u.data
    switch (d.case) {
      case 'folder':
        useWorkspaceStore.setState((s) => ({ folders: upsertById(s.folders, mapFolder(d.value)) }))
        break
      case 'file':
        useWorkspaceStore.setState((s) => ({ files: upsertById(s.files, mapDriveFile(d.value), true) }))
        break
      case 'transfer':
        useWorkspaceStore.setState((s) => ({ transfers: upsertById(s.transfers, mapTransfer(d.value), true) }))
        break
      case 'assignment':
        useWorkspaceStore.setState((s) => ({ assignments: upsertById(s.assignments, mapAssignment(d.value), true) }))
        break
      case 'branch':
        useWorkspaceStore.setState((s) => ({ branches: upsertById(s.branches, mapBranch(d.value), true) }))
        break
      case 'agent':
        useWorkspaceStore.setState((s) => ({ agents: upsertById(s.agents, mapAgent(d.value)) }))
        break
      case 'member':
        useWorkspaceStore.setState((s) => ({ teammates: upsertById(s.teammates, mapMember(d.value)) }))
        break
      case 'notification':
        useWorkspaceStore.setState((s) => ({ notifications: upsertById(s.notifications, mapNotification(d.value), true) }))
        break
      case 'audit':
        useWorkspaceStore.setState((s) => ({ audit: upsertById(s.audit, mapAudit(d.value), true) }))
        break
      case 'activity':
        useWorkspaceStore.setState((s) => ({ activity: upsertById(s.activity, mapActivity(d.value), true) }))
        break
      case 'settings':
        useWorkspaceStore.setState({ settings: mapSettings(d.value) })
        break
    }
  } else if (payload.case === 'remove') {
    const { entity, id } = payload.value
    switch (entity) {
      case 'folder':
        useWorkspaceStore.setState((s) => ({ folders: s.folders.filter((x) => x.id !== id) }))
        break
      case 'file':
        useWorkspaceStore.setState((s) => ({ files: s.files.filter((x) => x.id !== id) }))
        break
      case 'transfer':
        useWorkspaceStore.setState((s) => ({ transfers: s.transfers.filter((x) => x.id !== id) }))
        break
      case 'agent':
        useWorkspaceStore.setState((s) => ({ agents: s.agents.filter((x) => x.id !== id) }))
        break
    }
  } else if (payload.case === 'transferProgress') {
    const tp = payload.value
    useWorkspaceStore.setState((s) => ({
      transfers: s.transfers.map((t) =>
        t.id === tp.transferId
          ? {
              ...t,
              progress: Math.round(tp.progress),
              completedAt: tp.state === 'done' ? 'Just now' : t.completedAt,
            }
          : t,
      ),
    }))
  }
}
