package mcpserver

import (
	"context"
	"net/http"
	"testing"

	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/ydoc"
)

func TestMCPAuth(t *testing.T) {
	eng, err := core.Open(t.TempDir())
	if err != nil {
		t.Fatalf("core.Open: %v", err)
	}
	defer eng.Close()

	_, tok, _, err := eng.ConnectAgent("", "Codex", "Codex", "Local", []*agentdropv1.AgentScope{
		{Path: "Marketing", Permission: "Branch only"},
	}, "8h", "")
	if err != nil {
		t.Fatalf("ConnectAgent: %v", err)
	}

	srv := NewServer(eng, ydoc.NewManager())
	endpoint, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatalf("srv.Start: %v", err)
	}
	defer srv.Close(context.Background())

	// Missing token -> 401
	resp, err := http.Post(endpoint, "application/json", nil)
	if err != nil {
		t.Fatalf("http.Post: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	// Valid token passes auth middleware (reaches MCP handler)
	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do auth: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode == http.StatusUnauthorized {
		t.Fatalf("expected valid token to pass auth, got 401")
	}
}
