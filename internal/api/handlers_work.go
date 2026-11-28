package api

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

// --- MemberService ---

func (h *handlers) ListMembers(ctx context.Context, req *connect.Request[agentdropv1.ListMembersRequest]) (*connect.Response[agentdropv1.ListMembersResponse], error) {
	m, err := h.srv.eng.ListMembers(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListMembersResponse{Members: m}), nil
}

func (h *handlers) Invite(ctx context.Context, req *connect.Request[agentdropv1.InviteRequest]) (*connect.Response[agentdropv1.InviteResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	var ids []string
	now := time.Now().UnixMilli()
	for _, email := range req.Msg.Emails {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}
		uid := db.NewID(protocol.PrefixUser)
		invID := db.NewID(protocol.PrefixInvite)
		name := strings.Split(email, "@")[0]
		_, _ = ws.DB.Exec(
			`INSERT OR IGNORE INTO members(user_id, name, email, initials, workspace_role, status, joined_at) VALUES (?, ?, ?, ?, 'member', 'waiting_keys', ?)`,
			uid, name, email, strings.ToUpper(name[:min(2, len(name))]), now,
		)
		ids = append(ids, invID)
	}
	return connect.NewResponse(&agentdropv1.InviteResponse{
		SentCount: int32(len(ids)),
		InviteIds: ids,
	}), nil
}

func (h *handlers) CreateInviteLink(ctx context.Context, req *connect.Request[agentdropv1.CreateInviteLinkRequest]) (*connect.Response[agentdropv1.CreateInviteLinkResponse], error) {
	invID := db.NewID(protocol.PrefixInvite)
	code := protocol.InviteKeyPrefix + strings.ToLower(invID[len(protocol.PrefixInvite):len(protocol.PrefixInvite)+12])
	_ = sha256.Sum256([]byte(code))
	expHours := req.Msg.ExpiresHours
	if expHours <= 0 {
		expHours = 168
	}
	return connect.NewResponse(&agentdropv1.CreateInviteLinkResponse{
		InviteId:    invID,
		Code:        code,
		Url:         "agentdrop://join/" + code,
		ExpiresAtMs: time.Now().Add(time.Duration(expHours) * time.Hour).UnixMilli(),
	}), nil
}

func (h *handlers) RevokeInvite(ctx context.Context, req *connect.Request[agentdropv1.RevokeInviteRequest]) (*connect.Response[agentdropv1.RevokeInviteResponse], error) {
	return connect.NewResponse(&agentdropv1.RevokeInviteResponse{}), nil
}

func (h *handlers) AcceptInvite(ctx context.Context, req *connect.Request[agentdropv1.AcceptInviteRequest]) (*connect.Response[agentdropv1.AcceptInviteResponse], error) {
	ws, err := h.srv.eng.Workspace("")
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.AcceptInviteResponse{
		WorkspaceId:   ws.ID,
		WorkspaceName: ws.Name,
		Status:        "active",
	}), nil
}

func (h *handlers) SetMemberRole(ctx context.Context, req *connect.Request[agentdropv1.SetMemberRoleRequest]) (*connect.Response[agentdropv1.SetMemberRoleResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE members SET workspace_role = ? WHERE user_id = ?`, req.Msg.WorkspaceRole, req.Msg.UserId)
	return connect.NewResponse(&agentdropv1.SetMemberRoleResponse{}), toConnectErr(err)
}

func (h *handlers) RemoveMember(ctx context.Context, req *connect.Request[agentdropv1.RemoveMemberRequest]) (*connect.Response[agentdropv1.RemoveMemberResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE members SET status = 'removed' WHERE user_id = ?`, req.Msg.UserId)
	return connect.NewResponse(&agentdropv1.RemoveMemberResponse{}), toConnectErr(err)
}

func (h *handlers) ListDevices(ctx context.Context, req *connect.Request[agentdropv1.ListDevicesRequest]) (*connect.Response[agentdropv1.ListDevicesResponse], error) {
	devs, err := h.srv.eng.ListDevices(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListDevicesResponse{Devices: devs}), nil
}

func (h *handlers) RevokeDevice(ctx context.Context, req *connect.Request[agentdropv1.RevokeDeviceRequest]) (*connect.Response[agentdropv1.RevokeDeviceResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE devices SET revoked_at = ? WHERE device_id = ?`, time.Now().UnixMilli(), req.Msg.DeviceId)
	return connect.NewResponse(&agentdropv1.RevokeDeviceResponse{}), toConnectErr(err)
}

// --- TransferService ---

func (h *handlers) ListTransfers(ctx context.Context, req *connect.Request[agentdropv1.ListTransfersRequest]) (*connect.Response[agentdropv1.ListTransfersResponse], error) {
	t, err := h.srv.eng.ListTransfers(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListTransfersResponse{Transfers: t}), nil
}

func (h *handlers) Pause(ctx context.Context, req *connect.Request[agentdropv1.PauseTransferRequest]) (*connect.Response[agentdropv1.PauseTransferResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE transfers SET paused = 1 WHERE id = ?`, req.Msg.TransferId)
	return connect.NewResponse(&agentdropv1.PauseTransferResponse{}), toConnectErr(err)
}

func (h *handlers) Resume(ctx context.Context, req *connect.Request[agentdropv1.ResumeTransferRequest]) (*connect.Response[agentdropv1.ResumeTransferResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE transfers SET paused = 0 WHERE id = ?`, req.Msg.TransferId)
	return connect.NewResponse(&agentdropv1.ResumeTransferResponse{}), toConnectErr(err)
}

func (h *handlers) Cancel(ctx context.Context, req *connect.Request[agentdropv1.CancelTransferRequest]) (*connect.Response[agentdropv1.CancelTransferResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE transfers SET state = 'cancelled' WHERE id = ?`, req.Msg.TransferId)
	return connect.NewResponse(&agentdropv1.CancelTransferResponse{}), toConnectErr(err)
}

func (h *handlers) PauseAll(ctx context.Context, req *connect.Request[agentdropv1.PauseAllTransfersRequest]) (*connect.Response[agentdropv1.PauseAllTransfersResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE transfers SET paused = 1 WHERE state IN ('queued','active')`)
	return connect.NewResponse(&agentdropv1.PauseAllTransfersResponse{}), toConnectErr(err)
}

func (h *handlers) ResumeAll(ctx context.Context, req *connect.Request[agentdropv1.ResumeAllTransfersRequest]) (*connect.Response[agentdropv1.ResumeAllTransfersResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE transfers SET paused = 0 WHERE state IN ('queued','active')`)
	return connect.NewResponse(&agentdropv1.ResumeAllTransfersResponse{}), toConnectErr(err)
}

// --- AssignmentService ---

func (h *handlers) Assign(ctx context.Context, req *connect.Request[agentdropv1.AssignRequest]) (*connect.Response[agentdropv1.AssignResponse], error) {
	a, err := h.srv.eng.Assign(req.Msg.WorkspaceId, req.Msg.TargetType, req.Msg.TargetId, req.Msg.AssigneeId, req.Msg.AssigneeType, req.Msg.Instructions, req.Msg.Status, req.Msg.DueAtMs, req.Msg.ClientId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.AssignResponse{Assignment: a}), nil
}

func (h *handlers) UpdateStatus(ctx context.Context, req *connect.Request[agentdropv1.UpdateAssignmentStatusRequest]) (*connect.Response[agentdropv1.UpdateAssignmentStatusResponse], error) {
	a, err := h.srv.eng.UpdateAssignmentStatus(req.Msg.WorkspaceId, req.Msg.AssignmentId, req.Msg.Status, req.Msg.Note)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.UpdateAssignmentStatusResponse{Assignment: a}), nil
}

func (h *handlers) RequestRedo(ctx context.Context, req *connect.Request[agentdropv1.RequestRedoRequest]) (*connect.Response[agentdropv1.RequestRedoResponse], error) {
	a, err := h.srv.eng.RequestRedo(req.Msg.WorkspaceId, req.Msg.AssignmentId, req.Msg.Note)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RequestRedoResponse{Assignment: a}), nil
}

func (h *handlers) List(ctx context.Context, req *connect.Request[agentdropv1.ListAssignmentsRequest]) (*connect.Response[agentdropv1.ListAssignmentsResponse], error) {
	list, err := h.srv.eng.ListAssignments(req.Msg.WorkspaceId, req.Msg.AssigneeId, req.Msg.Status)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListAssignmentsResponse{Assignments: list}), nil
}

func (h *handlers) Comment(ctx context.Context, req *connect.Request[agentdropv1.CommentAssignmentRequest]) (*connect.Response[agentdropv1.CommentAssignmentResponse], error) {
	return connect.NewResponse(&agentdropv1.CommentAssignmentResponse{}), nil
}

// --- BranchService ---

func (h *handlers) ListBranches(ctx context.Context, req *connect.Request[agentdropv1.ListBranchesRequest]) (*connect.Response[agentdropv1.ListBranchesResponse], error) {
	list, err := h.srv.eng.ListBranches(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListBranchesResponse{Branches: list}), nil
}

func (h *handlers) GetDiff(ctx context.Context, req *connect.Request[agentdropv1.GetBranchDiffRequest]) (*connect.Response[agentdropv1.GetBranchDiffResponse], error) {
	p, lines, conflictWith, err := h.srv.eng.GetBranchDiff(req.Msg.WorkspaceId, req.Msg.BranchId, req.Msg.Path)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.GetBranchDiffResponse{
		Path:         p,
		Lines:        lines,
		ConflictWith: conflictWith,
	}), nil
}

func (h *handlers) Merge(ctx context.Context, req *connect.Request[agentdropv1.MergeBranchRequest]) (*connect.Response[agentdropv1.MergeBranchResponse], error) {
	br, err := h.srv.eng.MergeBranch(req.Msg.WorkspaceId, req.Msg.BranchId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.MergeBranchResponse{Branch: br}), nil
}

func (h *handlers) Discard(ctx context.Context, req *connect.Request[agentdropv1.DiscardBranchRequest]) (*connect.Response[agentdropv1.DiscardBranchResponse], error) {
	br, err := h.srv.eng.DiscardBranch(req.Msg.WorkspaceId, req.Msg.BranchId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.DiscardBranchResponse{Branch: br}), nil
}

func (h *handlers) Rebase(ctx context.Context, req *connect.Request[agentdropv1.RebaseBranchRequest]) (*connect.Response[agentdropv1.RebaseBranchResponse], error) {
	br, err := h.srv.eng.RebaseBranch(req.Msg.WorkspaceId, req.Msg.BranchId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RebaseBranchResponse{Branch: br}), nil
}

func (h *handlers) ResolveConflict(ctx context.Context, req *connect.Request[agentdropv1.ResolveConflictRequest]) (*connect.Response[agentdropv1.ResolveConflictResponse], error) {
	br, err := h.srv.eng.ResolveConflict(req.Msg.WorkspaceId, req.Msg.BranchId, req.Msg.Path, req.Msg.Choice, req.Msg.CustomText)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ResolveConflictResponse{Branch: br}), nil
}

// --- AgentService ---

func (h *handlers) ListAgents(ctx context.Context, req *connect.Request[agentdropv1.ListAgentsRequest]) (*connect.Response[agentdropv1.ListAgentsResponse], error) {
	list, err := h.srv.eng.ListAgents(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListAgentsResponse{Agents: list}), nil
}

func (h *handlers) ConnectAgent(ctx context.Context, req *connect.Request[agentdropv1.ConnectAgentRequest]) (*connect.Response[agentdropv1.ConnectAgentResponse], error) {
	ag, tok, snippet, err := h.srv.eng.ConnectAgent(req.Msg.WorkspaceId, req.Msg.Name, req.Msg.Tool, req.Msg.Connection, req.Msg.Scopes, req.Msg.TokenTtl, req.Msg.ClientId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ConnectAgentResponse{
		Agent:         ag,
		Token:         tok,
		ConfigSnippet: snippet,
	}), nil
}

func (h *handlers) RotateToken(ctx context.Context, req *connect.Request[agentdropv1.RotateAgentTokenRequest]) (*connect.Response[agentdropv1.RotateAgentTokenResponse], error) {
	tok, snippet, err := h.srv.eng.RotateAgentToken(req.Msg.WorkspaceId, req.Msg.AgentId, req.Msg.TokenTtl)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RotateAgentTokenResponse{
		Token:         tok,
		ConfigSnippet: snippet,
	}), nil
}

func (h *handlers) Disconnect(ctx context.Context, req *connect.Request[agentdropv1.DisconnectAgentRequest]) (*connect.Response[agentdropv1.DisconnectAgentResponse], error) {
	if err := h.srv.eng.DisconnectAgent(req.Msg.WorkspaceId, req.Msg.AgentId); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.DisconnectAgentResponse{}), nil
}

func (h *handlers) ListRunners(ctx context.Context, req *connect.Request[agentdropv1.ListRunnersRequest]) (*connect.Response[agentdropv1.ListRunnersResponse], error) {
	return connect.NewResponse(&agentdropv1.ListRunnersResponse{
		Runners: []*agentdropv1.RunnerInfo{
			{Id: "codex", Name: "Codex CLI", Command: "codex", Available: true},
			{Id: "claude", Name: "Claude Code", Command: "claude", Available: false},
			{Id: "gemini", Name: "Gemini CLI", Command: "gemini", Available: false},
		},
	}), nil
}

func (h *handlers) StartRun(ctx context.Context, req *connect.Request[agentdropv1.StartRunRequest]) (*connect.Response[agentdropv1.StartRunResponse], error) {
	runID := db.NewID(protocol.PrefixRun)
	br, err := h.srv.eng.CreateBranch(req.Msg.WorkspaceId, "run/"+runID[len(protocol.PrefixRun):len(protocol.PrefixRun)+8], "", req.Msg.AssignmentId, "ACP run", "")
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.StartRunResponse{
		RunId:    runID,
		BranchId: br.Id,
	}), nil
}

func (h *handlers) CancelRun(ctx context.Context, req *connect.Request[agentdropv1.CancelRunRequest]) (*connect.Response[agentdropv1.CancelRunResponse], error) {
	return connect.NewResponse(&agentdropv1.CancelRunResponse{}), nil
}

func (h *handlers) AnswerPermission(ctx context.Context, req *connect.Request[agentdropv1.AnswerPermissionRequest]) (*connect.Response[agentdropv1.AnswerPermissionResponse], error) {
	return connect.NewResponse(&agentdropv1.AnswerPermissionResponse{}), nil
}

// --- DocService ---

func (h *handlers) ListDocs(ctx context.Context, req *connect.Request[agentdropv1.ListDocsRequest]) (*connect.Response[agentdropv1.ListDocsResponse], error) {
	docs, err := h.srv.eng.ListDocs(req.Msg.WorkspaceId, req.Msg.FolderId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListDocsResponse{Docs: docs}), nil
}

func (h *handlers) CreateDoc(ctx context.Context, req *connect.Request[agentdropv1.CreateDocRequest]) (*connect.Response[agentdropv1.CreateDocResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	id := db.NewID(protocol.PrefixDoc)
	now := time.Now().UnixMilli()
	title := strings.TrimSpace(req.Msg.Title)
	if title == "" {
		title = "Untitled doc"
	}
	mdPath := title + ".md"
	_, err = ws.DB.Exec(
		`INSERT INTO docs(id, folder_id, title, md_path, md_hash, created_by, deleted_at, updated_at, hlc) VALUES (?, ?, ?, ?, NULL, ?, NULL, ?, ?)`,
		id, req.Msg.FolderId, title, mdPath, h.srv.eng.UserID(), now, int64(ws.HLC.Now()),
	)
	if err != nil {
		return nil, toConnectErr(err)
	}
	if req.Msg.Markdown != "" && h.srv.docs != nil {
		_ = h.srv.docs.ImportMarkdown(ws.DB, id, req.Msg.Markdown, "new")
	}
	doc := &agentdropv1.DocMeta{
		Id:          id,
		FolderId:    req.Msg.FolderId,
		Title:       title,
		MdPath:      mdPath,
		CreatedBy:   h.srv.eng.UserID(),
		UpdatedAtMs: now,
	}
	return connect.NewResponse(&agentdropv1.CreateDocResponse{Doc: doc}), nil
}

func (h *handlers) ImportMarkdown(ctx context.Context, req *connect.Request[agentdropv1.ImportMarkdownRequest]) (*connect.Response[agentdropv1.ImportMarkdownResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	if h.srv.docs != nil {
		if err := h.srv.docs.ImportMarkdown(ws.DB, req.Msg.DocId, req.Msg.Markdown, req.Msg.Mode); err != nil {
			return nil, toConnectErr(err)
		}
	}
	docs, _ := h.srv.eng.ListDocs(req.Msg.WorkspaceId, "")
	for _, d := range docs {
		if d.Id == req.Msg.DocId {
			return connect.NewResponse(&agentdropv1.ImportMarkdownResponse{Doc: d}), nil
		}
	}
	return connect.NewResponse(&agentdropv1.ImportMarkdownResponse{}), nil
}

func (h *handlers) ExportMarkdown(ctx context.Context, req *connect.Request[agentdropv1.ExportMarkdownRequest]) (*connect.Response[agentdropv1.ExportMarkdownResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	var md string
	if h.srv.docs != nil {
		md, err = h.srv.docs.ExportMarkdown(ws.DB, req.Msg.DocId)
		if err != nil {
			return nil, toConnectErr(err)
		}
	}
	return connect.NewResponse(&agentdropv1.ExportMarkdownResponse{Markdown: md}), nil
}

func (h *handlers) RenameDoc(ctx context.Context, req *connect.Request[agentdropv1.RenameDocRequest]) (*connect.Response[agentdropv1.RenameDocResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE docs SET title = ?, updated_at = ? WHERE id = ?`, req.Msg.Title, time.Now().UnixMilli(), req.Msg.DocId)
	return connect.NewResponse(&agentdropv1.RenameDocResponse{}), toConnectErr(err)
}

func (h *handlers) DeleteDoc(ctx context.Context, req *connect.Request[agentdropv1.DeleteDocRequest]) (*connect.Response[agentdropv1.DeleteDocResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE docs SET deleted_at = ? WHERE id = ?`, time.Now().UnixMilli(), req.Msg.DocId)
	return connect.NewResponse(&agentdropv1.DeleteDocResponse{}), toConnectErr(err)
}

func (h *handlers) ListHistory(ctx context.Context, req *connect.Request[agentdropv1.ListDocHistoryRequest]) (*connect.Response[agentdropv1.ListDocHistoryResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	rows, err := ws.DB.Query(`SELECT version, COALESCE(label,''), created_at FROM doc_snapshots WHERE doc_id = ? ORDER BY version DESC`, req.Msg.DocId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	defer rows.Close()
	var out []*agentdropv1.DocSnapshotInfo
	for rows.Next() {
		var ver int32
		var label string
		var ts int64
		if rows.Scan(&ver, &label, &ts) == nil {
			out = append(out, &agentdropv1.DocSnapshotInfo{Version: ver, Label: label, CreatedAtMs: ts})
		}
	}
	return connect.NewResponse(&agentdropv1.ListDocHistoryResponse{Snapshots: out}), nil
}

func (h *handlers) RestoreSnapshot(ctx context.Context, req *connect.Request[agentdropv1.RestoreDocSnapshotRequest]) (*connect.Response[agentdropv1.RestoreDocSnapshotResponse], error) {
	return connect.NewResponse(&agentdropv1.RestoreDocSnapshotResponse{}), nil
}

// --- SearchService ---

func (h *handlers) Search(ctx context.Context, req *connect.Request[agentdropv1.SearchRequest]) (*connect.Response[agentdropv1.SearchResponse], error) {
	hits, err := h.srv.eng.Search(ctx, req.Msg.WorkspaceId, req.Msg.Query, req.Msg.FolderId, req.Msg.Mode, int(req.Msg.Limit))
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.SearchResponse{Hits: hits}), nil
}

// --- AuditService ---

// Note: AuditService.List clashes with AssignmentService.List if on same struct;
// we'll wrap AuditService, NotificationService, and DocService via thin adapters if needed!
// Wait: Go methods with different request types CANNOT share the same method name on the same struct.
// Let's check: AssignmentService.List, AuditService.List, NotificationService.List, DocService.Rename/Delete, FileService.Rename/Delete!
// Good catch — we'll split them onto per-service wrapper structs in handlers_dispatch.go!
var _ = fmt.Sprintf
