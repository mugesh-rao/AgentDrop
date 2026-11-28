import { HashRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AppShell } from './components/layout/AppShell'
import { AssignFileModal, ConnectAgentModal, DropFilesModal, InviteTeamModal } from './components/modals/AppModals'
import { OnboardingWizard } from './components/modals/OnboardingWizard'
import { SettingsModal } from './components/modals/SettingsModal'
import { Toaster } from './components/ui'
import { AgentsPage } from './pages/AgentsPage'
import { AssignmentsPage } from './pages/AssignmentsPage'
import { AuditLogPage } from './pages/AuditLogPage'
import { BranchesPage } from './pages/BranchesPage'
import { DocsPage } from './pages/DocsPage'
import { DropsPage } from './pages/DropsPage'
import { FilesPage } from './pages/FilesPage'
import { HomePage } from './pages/HomePage'
import { SearchPage } from './pages/SearchPage'
import { useWorkspaceStore } from './store/useWorkspaceStore'

/** Opening /settings (old link) shows the settings window over Home. */
function SettingsRedirect() {
  const openSettings = useWorkspaceStore((s) => s.openSettings)
  queueMicrotask(() => openSettings('general'))
  return <Navigate to="/" replace />
}

export function App() {
  const dropOpen = useWorkspaceStore((s) => s.dropModal.open)
  const dropFolder = useWorkspaceStore((s) => s.dropModal.folderId)
  const onboardingOpen = useWorkspaceStore((s) => s.onboardingOpen)
  const setOnboardingOpen = useWorkspaceStore((s) => s.setOnboardingOpen)
  return (
    <HashRouter>
      <AppShell>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/drops" element={<DropsPage />} />
          <Route path="/transfers" element={<Navigate to="/drops" replace />} />
          <Route path="/assignments" element={<AssignmentsPage />} />
          <Route path="/files" element={<FilesPage />} />
          <Route path="/files/:folderId" element={<FilesPage />} />
          <Route path="/docs" element={<DocsPage />} />
          <Route path="/docs/:docId" element={<DocsPage />} />
          <Route path="/branches" element={<BranchesPage />} />
          <Route path="/agents" element={<AgentsPage />} />
          <Route path="/search" element={<SearchPage />} />
          <Route path="/audit" element={<AuditLogPage />} />
          <Route path="/settings" element={<SettingsRedirect />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AppShell>
      <AssignFileModal />
      {/* Remount per open so the folder default and picked files reset */}
      <DropFilesModal key={`${dropOpen}-${dropFolder ?? ''}`} />
      <InviteTeamModal />
      <ConnectAgentModal />
      <SettingsModal />
      <OnboardingWizard open={onboardingOpen} onClose={() => setOnboardingOpen(false)} />
      <Toaster />
    </HashRouter>
  )
}

export default App
