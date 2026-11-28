import type { DaemonClients } from './clients'
import type { GetSnapshotResponse } from '../gen/agentdrop/v1/session_workspace_pb'
import type { DaemonEvent } from '../gen/agentdrop/v1/work_agents_pb'

export interface EventLoopOptions {
  clients: DaemonClients
  workspaceId?: string
  onSnapshot: (snap: GetSnapshotResponse) => void
  onEvent: (ev: DaemonEvent) => void
  onConnectionChange?: (online: boolean) => void
}

export function startEventLoop(opts: EventLoopOptions): () => void {
  let stopped = false
  let controller: AbortController | null = null

  async function run() {
    let cursor = 0n
    while (!stopped) {
      controller = new AbortController()
      try {
        const snap = await opts.clients.workspace.getSnapshot(
          { workspaceId: opts.workspaceId ?? '' },
          { signal: controller.signal },
        )
        cursor = snap.cursor
        opts.onSnapshot(snap)
        opts.onConnectionChange?.(true)

        for await (const ev of opts.clients.events.subscribe(
          { workspaceId: opts.workspaceId ?? '', fromCursor: cursor },
          { signal: controller.signal },
        )) {
          if (stopped) break
          if (ev.resyncRequired) {
            break
          }
          if (ev.cursor > cursor) {
            cursor = ev.cursor
          }
          opts.onEvent(ev)
        }
      } catch {
        if (stopped) break
        opts.onConnectionChange?.(false)
        await new Promise((r) => setTimeout(r, 1500))
      }
    }
  }

  void run()
  return () => {
    stopped = true
    controller?.abort()
  }
}
