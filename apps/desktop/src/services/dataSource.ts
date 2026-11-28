import { createDaemonClients, type DaemonClients } from './clients'
import { getDaemonConnection, type DaemonStatus } from './connection'
import { startEventLoop } from './events'
import { createDaemonTransport } from './transport'
import type { GetSnapshotResponse } from '../gen/agentdrop/v1/session_workspace_pb'
import type { DaemonEvent } from '../gen/agentdrop/v1/work_agents_pb'

let activeClients: DaemonClients | null = null
let activeStatus: DaemonStatus = 'starting'
let activeWsUrl = ''
let activeToken = ''

export function getClients(): DaemonClients | null {
  return activeClients
}

export function getDaemonStatus(): DaemonStatus {
  return activeStatus
}

export function getDocsSocketBase(): { wsUrl: string; token: string } | null {
  if (!activeWsUrl || !activeToken) return null
  return { wsUrl: activeWsUrl, token: activeToken }
}

export interface BootstrapCallbacks {
  onSnapshot: (snap: GetSnapshotResponse) => void
  onEvent: (ev: DaemonEvent) => void
  onStatusChange?: (status: DaemonStatus) => void
}

export async function bootstrapDaemon(cb: BootstrapCallbacks): Promise<() => void> {
  activeStatus = 'starting'
  cb.onStatusChange?.('starting')

  const conn = await getDaemonConnection()
  if (!conn) {
    activeClients = null
    activeStatus = 'demo'
    cb.onStatusChange?.('demo')
    return () => {}
  }

  activeWsUrl = conn.wsUrl
  activeToken = conn.token
  const transport = createDaemonTransport(conn.apiUrl, conn.token)
  activeClients = createDaemonClients(transport)
  activeStatus = 'ready'
  cb.onStatusChange?.('ready')

  return startEventLoop({
    clients: activeClients,
    onSnapshot: cb.onSnapshot,
    onEvent: cb.onEvent,
    onConnectionChange: (online) => {
      activeStatus = online ? 'ready' : 'stopped'
      cb.onStatusChange?.(activeStatus)
    },
  })
}
