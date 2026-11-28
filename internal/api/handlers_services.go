package api

import (
	"context"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

type docHandler struct{ srv *Server }
type auditHandler struct{ srv *Server }
type settingsHandler struct{ srv *Server }
type notificationHandler struct{ srv *Server }

// --- DocService ---

func (h *docHandler) ListDocs(ctx context.Context, req *connect.Request[agentdropv1.ListDocsRequest]) (*connect.Response[agentdropv1.ListDocsResponse], error) {
	docs, err := h.srv.eng.ListDocs(req.Msg.WorkspaceId, req.Msg.FolderId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListDocsResponse{Docs: docs}), nil
}

func (h *docHandler) CreateDoc(ctx context.Context, req *connect.Request[agentdropv1.CreateDocRequest]) (*connect.Response[agentdropv1.CreateDocResponse], error) {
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

func (h *docHandler) ImportMarkdown(ctx context.Context, req *connect.Request[agentdropv1.ImportMarkdownRequest]) (*connect.Response[agentdropv1.ImportMarkdownResponse], error) {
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

func (h *docHandler) ExportMarkdown(ctx context.Context, req *connect.Request[agentdropv1.ExportMarkdownRequest]) (*connect.Response[agentdropv1.ExportMarkdownResponse], error) {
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

func (h *docHandler) Rename(ctx context.Context, req *connect.Request[agentdropv1.RenameDocRequest]) (*connect.Response[agentdropv1.RenameDocResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE docs SET title = ?, updated_at = ? WHERE id = ?`, req.Msg.Title, time.Now().UnixMilli(), req.Msg.DocId)
	return connect.NewResponse(&agentdropv1.RenameDocResponse{}), toConnectErr(err)
}

func (h *docHandler) Delete(ctx context.Context, req *connect.Request[agentdropv1.DeleteDocRequest]) (*connect.Response[agentdropv1.DeleteDocResponse], error) {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	_, err = ws.DB.Exec(`UPDATE docs SET deleted_at = ? WHERE id = ?`, time.Now().UnixMilli(), req.Msg.DocId)
	return connect.NewResponse(&agentdropv1.DeleteDocResponse{}), toConnectErr(err)
}

func (h *docHandler) ListHistory(ctx context.Context, req *connect.Request[agentdropv1.ListDocHistoryRequest]) (*connect.Response[agentdropv1.ListDocHistoryResponse], error) {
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

func (h *docHandler) RestoreSnapshot(ctx context.Context, req *connect.Request[agentdropv1.RestoreDocSnapshotRequest]) (*connect.Response[agentdropv1.RestoreDocSnapshotResponse], error) {
	return connect.NewResponse(&agentdropv1.RestoreDocSnapshotResponse{}), nil
}

// --- AuditService ---

func (h *auditHandler) List(ctx context.Context, req *connect.Request[agentdropv1.ListAuditRequest]) (*connect.Response[agentdropv1.ListAuditResponse], error) {
	events, err := h.srv.eng.ListAudit(req.Msg.WorkspaceId, req.Msg.Action, req.Msg.ActorId, int(req.Msg.Limit))
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListAuditResponse{Events: events}), nil
}

func (h *auditHandler) Export(ctx context.Context, req *connect.Request[agentdropv1.ExportAuditRequest]) (*connect.Response[agentdropv1.ExportAuditResponse], error) {
	content, filename, err := h.srv.eng.ExportAudit(req.Msg.WorkspaceId, req.Msg.Format)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ExportAuditResponse{Content: content, Filename: filename}), nil
}

func (h *auditHandler) Verify(ctx context.Context, req *connect.Request[agentdropv1.VerifyAuditRequest]) (*connect.Response[agentdropv1.VerifyAuditResponse], error) {
	valid, checked, detail, err := h.srv.eng.VerifyAudit(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.VerifyAuditResponse{Valid: valid, CheckedEntries: checked, ErrorDetail: detail}), nil
}

// --- SettingsService ---

func (h *settingsHandler) GetSettings(ctx context.Context, req *connect.Request[agentdropv1.GetSettingsRequest]) (*connect.Response[agentdropv1.GetSettingsResponse], error) {
	s, err := h.srv.eng.GetSettings(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.GetSettingsResponse{Settings: s}), nil
}

func (h *settingsHandler) UpdateDeviceSettings(ctx context.Context, req *connect.Request[agentdropv1.UpdateDeviceSettingsRequest]) (*connect.Response[agentdropv1.UpdateDeviceSettingsResponse], error) {
	s, err := h.srv.eng.UpdateDeviceSettings(req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.UpdateDeviceSettingsResponse{Settings: s}), nil
}

func (h *settingsHandler) UpdateWorkspacePolicy(ctx context.Context, req *connect.Request[agentdropv1.UpdateWorkspacePolicyRequest]) (*connect.Response[agentdropv1.UpdateWorkspacePolicyResponse], error) {
	s, err := h.srv.eng.UpdateWorkspacePolicy(req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.UpdateWorkspacePolicyResponse{Settings: s}), nil
}

func (h *settingsHandler) SetStorageBackend(ctx context.Context, req *connect.Request[agentdropv1.SetStorageBackendRequest]) (*connect.Response[agentdropv1.SetStorageBackendResponse], error) {
	s, err := h.srv.eng.GetSettings(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.SetStorageBackendResponse{Settings: s}), nil
}

func (h *settingsHandler) TestStorageBackend(ctx context.Context, req *connect.Request[agentdropv1.TestStorageBackendRequest]) (*connect.Response[agentdropv1.TestStorageBackendResponse], error) {
	res := h.srv.eng.TestServiceConnection(ctx, &agentdropv1.TestServiceConnectionRequest{
		WorkspaceId:     req.Msg.WorkspaceId,
		Service:         "storage",
		StorageProvider: "s3",
		S3Endpoint:      req.Msg.Endpoint,
		S3Region:        req.Msg.Region,
		S3Bucket:        req.Msg.Bucket,
		S3AccessKeyId:   req.Msg.AccessKeyId,
		S3SecretAccessKey: req.Msg.SecretAccessKey,
	})
	return connect.NewResponse(&agentdropv1.TestStorageBackendResponse{
		Ok:        res.Ok,
		Message:   res.Message,
		LatencyMs: res.LatencyMs,
	}), nil
}

func (h *settingsHandler) GetInfrastructureConfig(ctx context.Context, req *connect.Request[agentdropv1.GetInfrastructureConfigRequest]) (*connect.Response[agentdropv1.GetInfrastructureConfigResponse], error) {
	cfg, err := h.srv.eng.GetInfrastructureConfig(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(cfg), nil
}

func (h *settingsHandler) SaveInfrastructureConfig(ctx context.Context, req *connect.Request[agentdropv1.SaveInfrastructureConfigRequest]) (*connect.Response[agentdropv1.GetInfrastructureConfigResponse], error) {
	cfg, err := h.srv.eng.SaveInfrastructureConfig(req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(cfg), nil
}

func (h *settingsHandler) TestServiceConnection(ctx context.Context, req *connect.Request[agentdropv1.TestServiceConnectionRequest]) (*connect.Response[agentdropv1.TestServiceConnectionResponse], error) {
	res := h.srv.eng.TestServiceConnection(ctx, req.Msg)
	return connect.NewResponse(res), nil
}

// --- NotificationService ---

func (h *notificationHandler) List(ctx context.Context, req *connect.Request[agentdropv1.ListNotificationsRequest]) (*connect.Response[agentdropv1.ListNotificationsResponse], error) {
	list, err := h.srv.eng.ListNotifications(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListNotificationsResponse{Notifications: list}), nil
}

func (h *notificationHandler) MarkRead(ctx context.Context, req *connect.Request[agentdropv1.MarkNotificationReadRequest]) (*connect.Response[agentdropv1.MarkNotificationReadResponse], error) {
	return connect.NewResponse(&agentdropv1.MarkNotificationReadResponse{}), toConnectErr(h.srv.eng.MarkNotificationRead(req.Msg.WorkspaceId, req.Msg.NotificationId))
}

func (h *notificationHandler) MarkAllRead(ctx context.Context, req *connect.Request[agentdropv1.MarkAllNotificationsReadRequest]) (*connect.Response[agentdropv1.MarkAllNotificationsReadResponse], error) {
	return connect.NewResponse(&agentdropv1.MarkAllNotificationsReadResponse{}), toConnectErr(h.srv.eng.MarkAllNotificationsRead(req.Msg.WorkspaceId))
}
