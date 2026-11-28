package api

import (
	"context"
	"net/http"
	"testing"

	"connectrpc.com/connect"
	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1/agentdropv1connect"
	"github.com/agentdrop/agentdrop/internal/ydoc"
)

func TestAPISecurityAndConnectEndToEnd(t *testing.T) {
	eng, err := core.Open(t.TempDir())
	if err != nil {
		t.Fatalf("core.Open: %v", err)
	}
	defer eng.Close()

	token := "test-session-token-32bytes-0001"
	srv, err := NewServer(eng, ydoc.NewManager(), token, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	baseURL, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatalf("srv.Start: %v", err)
	}
	defer srv.Close(context.Background())

	// 1. Reject missing token
	resp, err := http.Post(baseURL+"/agentdrop.v1.SessionService/GetStatus", "application/json", nil)
	if err != nil {
		t.Fatalf("http.Post: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	// 2. Reject evil Origin
	reqEvil, _ := http.NewRequest(http.MethodPost, baseURL+"/agentdrop.v1.SessionService/GetStatus", nil)
	reqEvil.Header.Set("Origin", "https://evil.example.com")
	reqEvil.Header.Set("Authorization", "Bearer "+token)
	respEvil, err := http.DefaultClient.Do(reqEvil)
	if err != nil {
		t.Fatalf("Do evil: %v", err)
	}
	respEvil.Body.Close()
	if respEvil.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for evil origin, got %d", respEvil.StatusCode)
	}

	// 3. Authenticated Connect clients work end-to-end
	authClient := &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			r2 := r.Clone(r.Context())
			r2.Header.Set("Authorization", "Bearer "+token)
			return http.DefaultTransport.RoundTrip(r2)
		}),
	}
	folderClient := agentdropv1connect.NewFolderServiceClient(authClient, baseURL)
	wsClient := agentdropv1connect.NewWorkspaceServiceClient(authClient, baseURL)
	auditClient := agentdropv1connect.NewAuditServiceClient(authClient, baseURL)

	fResp, err := folderClient.CreateFolder(context.Background(), connect.NewRequest(&agentdropv1.CreateFolderRequest{
		Name:        "Finance",
		Description: "Budgets",
		Storage:     agentdropv1.FolderStorage_FOLDER_STORAGE_OFFLINE,
	}))
	if err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}
	if fResp.Msg.Folder.Name != "Finance" {
		t.Fatalf("expected Finance, got %q", fResp.Msg.Folder.Name)
	}

	snapResp, err := wsClient.GetSnapshot(context.Background(), connect.NewRequest(&agentdropv1.GetSnapshotRequest{}))
	if err != nil {
		t.Fatalf("GetSnapshot: %v", err)
	}
	if len(snapResp.Msg.Folders) != 1 {
		t.Fatalf("expected 1 folder in snapshot, got %d", len(snapResp.Msg.Folders))
	}

	verResp, err := auditClient.Verify(context.Background(), connect.NewRequest(&agentdropv1.VerifyAuditRequest{}))
	if err != nil || !verResp.Msg.Valid {
		t.Fatalf("VerifyAudit failed: valid=%v err=%v", verResp.Msg.Valid, err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
