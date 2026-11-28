import { useEffect, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { useWorkspaceStore } from '../../store/useWorkspaceStore'
import { Sidebar } from './Sidebar'
import { TopBar } from './TopBar'

export function AppShell({ children }: { children: ReactNode }) {
  const navigate = useNavigate()
  const openSettings = useWorkspaceStore((s) => s.openSettings)
  const toggleSidebar = useWorkspaceStore((s) => s.toggleSidebar)
  const tickTransfers = useWorkspaceStore((s) => s.tickTransfers)

  // Keyboard shortcuts: Ctrl/Cmd+K search, Ctrl/Cmd+, settings, Ctrl/Cmd+\ sidebar
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey)) return
      if (e.key.toLowerCase() === 'k') {
        e.preventDefault()
        navigate('/search')
      } else if (e.key === ',') {
        e.preventDefault()
        openSettings('general')
      } else if (e.key === '\\') {
        e.preventDefault()
        toggleSidebar()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [navigate, openSettings, toggleSidebar])

  // Live transfer progress
  useEffect(() => {
    const id = window.setInterval(tickTransfers, 1500)
    return () => window.clearInterval(id)
  }, [tickTransfers])

  return (
    <div className="flex h-screen w-full flex-col overflow-hidden bg-frame">
      <TopBar />
      <div className="flex min-h-0 flex-1 pb-3 pr-3">
        <Sidebar />
        <main className="relative min-w-0 flex-1 overflow-hidden rounded-[16px] bg-panel ring-1 ring-line">
          {children}
        </main>
      </div>
    </div>
  )
}
