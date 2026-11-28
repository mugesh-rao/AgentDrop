import { invoke, isTauri } from '@tauri-apps/api/core'

export interface RuntimeInfo {
  appVersion: string
  platform: string
  arch: string
  sidecarStatus: string
}

/** Returns native runtime info when running inside Tauri, or null in plain browser mode. */
export async function getRuntimeInfo(): Promise<RuntimeInfo | null> {
  if (!isTauri()) return null
  return invoke<RuntimeInfo>('get_runtime_info')
}
