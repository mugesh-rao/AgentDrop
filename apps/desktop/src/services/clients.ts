import { createClient, type Client, type Transport } from '@connectrpc/connect'
import {
  DocService,
  FileService,
  FolderService,
  SearchService,
  TransferService,
} from '../gen/agentdrop/v1/files_docs_pb'
import {
  MemberService,
  NotificationService,
  SessionService,
  SettingsService,
  WorkspaceService,
} from '../gen/agentdrop/v1/session_workspace_pb'
import {
  AgentService,
  AssignmentService,
  AuditService,
  BranchService,
  EventService,
} from '../gen/agentdrop/v1/work_agents_pb'

export interface DaemonClients {
  session: Client<typeof SessionService>
  workspace: Client<typeof WorkspaceService>
  member: Client<typeof MemberService>
  folder: Client<typeof FolderService>
  file: Client<typeof FileService>
  transfer: Client<typeof TransferService>
  assignment: Client<typeof AssignmentService>
  branch: Client<typeof BranchService>
  agent: Client<typeof AgentService>
  doc: Client<typeof DocService>
  search: Client<typeof SearchService>
  audit: Client<typeof AuditService>
  settings: Client<typeof SettingsService>
  notification: Client<typeof NotificationService>
  events: Client<typeof EventService>
}

export function createDaemonClients(transport: Transport): DaemonClients {
  return {
    session: createClient(SessionService, transport),
    workspace: createClient(WorkspaceService, transport),
    member: createClient(MemberService, transport),
    folder: createClient(FolderService, transport),
    file: createClient(FileService, transport),
    transfer: createClient(TransferService, transport),
    assignment: createClient(AssignmentService, transport),
    branch: createClient(BranchService, transport),
    agent: createClient(AgentService, transport),
    doc: createClient(DocService, transport),
    search: createClient(SearchService, transport),
    audit: createClient(AuditService, transport),
    settings: createClient(SettingsService, transport),
    notification: createClient(NotificationService, transport),
    events: createClient(EventService, transport),
  }
}
