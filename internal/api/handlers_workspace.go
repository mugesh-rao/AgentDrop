package api

import (
	"bytes"
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
)

func toConnectErr(err error) error {
	if err == nil {
		return nil
	}
	return connect.NewError(connect.CodeFailedPrecondition, err)
}

// --- WorkspaceService ---

func (h *handlers) ListWorkspaces(ctx context.Context, req *connect.Request[agentdropv1.ListWorkspacesRequest]) (*connect.Response[agentdropv1.ListWorkspacesResponse], error) {
	list, active := h.srv.eng.ListWorkspaces()
	return connect.NewResponse(&agentdropv1.ListWorkspacesResponse{
		Workspaces:        list,
		ActiveWorkspaceId: active,
	}), nil
}

func (h *handlers) CreateWorkspace(ctx context.Context, req *connect.Request[agentdropv1.CreateWorkspaceRequest]) (*connect.Response[agentdropv1.CreateWorkspaceResponse], error) {
	ws, err := h.srv.eng.CreateWorkspace(ctx, req.Msg.Name, req.Msg.ClientId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.CreateWorkspaceResponse{Workspace: ws}), nil
}

func (h *handlers) SwitchWorkspace(ctx context.Context, req *connect.Request[agentdropv1.SwitchWorkspaceRequest]) (*connect.Response[agentdropv1.SwitchWorkspaceResponse], error) {
	ws, err := h.srv.eng.SwitchWorkspace(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.SwitchWorkspaceResponse{Workspace: ws}), nil
}

func (h *handlers) GetSnapshot(ctx context.Context, req *connect.Request[agentdropv1.GetSnapshotRequest]) (*connect.Response[agentdropv1.GetSnapshotResponse], error) {
	snap, err := h.srv.eng.GetSnapshot(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(snap), nil
}

func (h *handlers) GetStats(ctx context.Context, req *connect.Request[agentdropv1.GetStatsRequest]) (*connect.Response[agentdropv1.GetStatsResponse], error) {
	st, err := h.srv.eng.GetStats(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(st), nil
}

// --- FolderService ---

func (h *handlers) CreateFolder(ctx context.Context, req *connect.Request[agentdropv1.CreateFolderRequest]) (*connect.Response[agentdropv1.CreateFolderResponse], error) {
	f, err := h.srv.eng.CreateFolder(req.Msg.WorkspaceId, req.Msg.Name, req.Msg.Description, req.Msg.Storage, req.Msg.ClientId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.CreateFolderResponse{Folder: f}), nil
}

func (h *handlers) RenameFolder(ctx context.Context, req *connect.Request[agentdropv1.RenameFolderRequest]) (*connect.Response[agentdropv1.RenameFolderResponse], error) {
	f, err := h.srv.eng.RenameFolder(req.Msg.WorkspaceId, req.Msg.FolderId, req.Msg.Name)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RenameFolderResponse{Folder: f}), nil
}

func (h *handlers) SetFolderRole(ctx context.Context, req *connect.Request[agentdropv1.SetFolderRoleRequest]) (*connect.Response[agentdropv1.SetFolderRoleResponse], error) {
	f, err := h.srv.eng.SetFolderRole(req.Msg.WorkspaceId, req.Msg.FolderId, req.Msg.ActorId, req.Msg.ActorType, req.Msg.Role, req.Msg.PathPrefix)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.SetFolderRoleResponse{Folder: f}), nil
}

func (h *handlers) SetFolderStorage(ctx context.Context, req *connect.Request[agentdropv1.SetFolderStorageRequest]) (*connect.Response[agentdropv1.SetFolderStorageResponse], error) {
	f, err := h.srv.eng.SetFolderStorage(req.Msg.WorkspaceId, req.Msg.FolderId, req.Msg.Storage)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.SetFolderStorageResponse{Folder: f}), nil
}

func (h *handlers) DeleteFolder(ctx context.Context, req *connect.Request[agentdropv1.DeleteFolderRequest]) (*connect.Response[agentdropv1.DeleteFolderResponse], error) {
	if err := h.srv.eng.DeleteFolder(req.Msg.WorkspaceId, req.Msg.FolderId); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.DeleteFolderResponse{}), nil
}

// --- FileService ---

func (h *handlers) ListFiles(ctx context.Context, req *connect.Request[agentdropv1.ListFilesRequest]) (*connect.Response[agentdropv1.ListFilesResponse], error) {
	files, err := h.srv.eng.ListFiles(req.Msg.WorkspaceId, req.Msg.FolderId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListFilesResponse{Files: files}), nil
}

func (h *handlers) GetFile(ctx context.Context, req *connect.Request[agentdropv1.GetFileRequest]) (*connect.Response[agentdropv1.GetFileResponse], error) {
	f, err := h.srv.eng.GetFile(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.GetFileResponse{File: f}), nil
}

func (h *handlers) ImportPaths(ctx context.Context, req *connect.Request[agentdropv1.ImportPathsRequest]) (*connect.Response[agentdropv1.ImportPathsResponse], error) {
	files, err := h.srv.eng.ImportPaths(ctx, req.Msg.WorkspaceId, req.Msg.FolderId, req.Msg.Paths, req.Msg.Note, req.Msg.AssignToId, req.Msg.AssignNote, req.Msg.ClientId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ImportPathsResponse{Files: files}), nil
}

func (h *handlers) Upload(ctx context.Context, stream *connect.ClientStream[agentdropv1.UploadChunkRequest]) (*connect.Response[agentdropv1.UploadResponse], error) {
	var wsID, folderID, path, note, clientID string
	var buf bytes.Buffer
	for stream.Receive() {
		msg := stream.Msg()
		if wsID == "" {
			wsID = msg.WorkspaceId
		}
		if folderID == "" {
			folderID = msg.FolderId
		}
		if path == "" {
			path = msg.Path
		}
		if note == "" {
			note = msg.Note
		}
		if clientID == "" {
			clientID = msg.ClientId
		}
		buf.Write(msg.Data)
	}
	if err := stream.Err(); err != nil {
		return nil, toConnectErr(err)
	}
	if folderID == "" || path == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("folder_id and path are required"))
	}
	df, err := h.srv.eng.CommitFileBytes(ctx, wsID, folderID, path, buf.Bytes(), h.srv.eng.UserID(), "human", note, "", clientID, nil)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.UploadResponse{File: df}), nil
}

func (h *handlers) Open(ctx context.Context, req *connect.Request[agentdropv1.OpenFileRequest]) (*connect.Response[agentdropv1.OpenFileResponse], error) {
	p, err := h.srv.eng.OpenFile(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.OpenFileResponse{LocalPath: p}), nil
}

func (h *handlers) ListVersions(ctx context.Context, req *connect.Request[agentdropv1.ListVersionsRequest]) (*connect.Response[agentdropv1.ListVersionsResponse], error) {
	vers, err := h.srv.eng.ListVersions(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListVersionsResponse{Versions: vers}), nil
}

func (h *handlers) RestoreVersion(ctx context.Context, req *connect.Request[agentdropv1.RestoreVersionRequest]) (*connect.Response[agentdropv1.RestoreVersionResponse], error) {
	f, err := h.srv.eng.RestoreVersion(ctx, req.Msg.WorkspaceId, req.Msg.FileId, req.Msg.VersionId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RestoreVersionResponse{File: f}), nil
}

func (h *handlers) MarkCurrent(ctx context.Context, req *connect.Request[agentdropv1.MarkCurrentRequest]) (*connect.Response[agentdropv1.MarkCurrentResponse], error) {
	f, err := h.srv.eng.MarkCurrent(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.MarkCurrentResponse{File: f}), nil
}

func (h *handlers) Rename(ctx context.Context, req *connect.Request[agentdropv1.RenameFileRequest]) (*connect.Response[agentdropv1.RenameFileResponse], error) {
	f, err := h.srv.eng.RenameFile(req.Msg.WorkspaceId, req.Msg.FileId, req.Msg.Name)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RenameFileResponse{File: f}), nil
}

func (h *handlers) Move(ctx context.Context, req *connect.Request[agentdropv1.MoveFileRequest]) (*connect.Response[agentdropv1.MoveFileResponse], error) {
	f, err := h.srv.eng.MoveFile(req.Msg.WorkspaceId, req.Msg.FileId, req.Msg.TargetFolderId, req.Msg.TargetPath)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.MoveFileResponse{File: f}), nil
}

func (h *handlers) Delete(ctx context.Context, req *connect.Request[agentdropv1.DeleteFileRequest]) (*connect.Response[agentdropv1.DeleteFileResponse], error) {
	if err := h.srv.eng.DeleteFile(req.Msg.WorkspaceId, req.Msg.FileId); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.DeleteFileResponse{}), nil
}

func (h *handlers) ListTrash(ctx context.Context, req *connect.Request[agentdropv1.ListTrashRequest]) (*connect.Response[agentdropv1.ListTrashResponse], error) {
	files, err := h.srv.eng.ListTrash(req.Msg.WorkspaceId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.ListTrashResponse{Files: files}), nil
}

func (h *handlers) Restore(ctx context.Context, req *connect.Request[agentdropv1.RestoreFileRequest]) (*connect.Response[agentdropv1.RestoreFileResponse], error) {
	f, err := h.srv.eng.RestoreFile(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.RestoreFileResponse{File: f}), nil
}

func (h *handlers) Compare(ctx context.Context, req *connect.Request[agentdropv1.CompareVersionsRequest]) (*connect.Response[agentdropv1.CompareVersionsResponse], error) {
	kind, lines, summary, err := h.srv.eng.CompareVersions(req.Msg.WorkspaceId, req.Msg.FileId, req.Msg.VersionAId, req.Msg.VersionBId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.CompareVersionsResponse{
		Kind:    kind,
		Lines:   lines,
		Summary: summary,
	}), nil
}

func (h *handlers) GetDependencies(ctx context.Context, req *connect.Request[agentdropv1.GetDependenciesRequest]) (*connect.Response[agentdropv1.GetDependenciesResponse], error) {
	f, err := h.srv.eng.GetFile(req.Msg.WorkspaceId, req.Msg.FileId)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&agentdropv1.GetDependenciesResponse{
		Dependencies: f.SourceDependencies,
	}), nil
}

// Keep unused core import satisfied if needed
var _ = core.SourceRef{}
