import { invoke } from '@tauri-apps/api/core'

export type DaemonStatus = 'starting' | 'ready' | 'stopped' | 'demo'

export interface DaemonConnection {
  apiUrl: string
  wsUrl: string
  mcpUrl: string
  token: string
  version: string
}

function isTauriRuntime(): boolean {
  return typeof window !== 'undefined' && '__TAURI_INTERNALS__' in window
}

export async function getDaemonConnection(): Promise<DaemonConnection | null> {
  if (import.meta.env.VITE_DEMO === '1') {
    return null
  }

  if (isTauriRuntime()) {
    try {
      const conn = await invoke<DaemonConnection>('get_daemon_connection')
      if (conn?.apiUrl && conn?.token) {
        return conn
      }
    } catch {
      // Fall through to env fallback
    }
  }

  const envUrl = import.meta.env.VITE_DAEMON_URL as string | undefined
  const envToken = import.meta.env.VITE_DAEMON_TOKEN as string | undefined
  if (envUrl && envToken) {
    const wsUrl = envUrl.replace(/^http:/i, 'ws:').replace(/^https:/i, 'wss:')
    return {
      apiUrl: envUrl,
      wsUrl,
      mcpUrl: 'http://127.0.0.1:3939/mcp',
      token: envToken,
      version: '0.3.0',
    }
  }

  return null
}

export async function restartDaemon(): Promise<DaemonConnection | null> {
  if (!isTauriRuntime()) return null
  return invoke<DaemonConnection>('restart_daemon')
}
