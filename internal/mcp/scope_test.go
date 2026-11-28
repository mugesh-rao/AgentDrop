package mcpserver

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/ydoc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

// An agent granted one folder must not see or change anything else.
func TestToolsStayInsideTokenScope(t *testing.T) {
	ctx := context.Background()
	eng, err := core.Open(t.TempDir())
	if err != nil {
		t.Fatalf("core.Open: %v", err)
	}
	defer eng.Close()

	add := func(folder, file, text string) (string, string) {
		f, err := eng.CreateFolder("", folder, "", agentdropv1.FolderStorage_FOLDER_STORAGE_ON_DEMAND, "")
		if err != nil {
			t.Fatalf("CreateFolder: %v", err)
		}
		df, err := eng.CommitFileBytes(ctx, "", f.Id, file, []byte(text), eng.UserID(), "human", "", "", "", nil)
		if err != nil {
			t.Fatalf("CommitFileBytes: %v", err)
		}
		return f.Id, df.Id
	}
	openID, openFile := add("Shared", "plan.md", "# Plan\nmangosteen launch notes\n")
	privateID, privateFile := add("Finance", "payroll.md", "# Payroll\nzebrafinch salary figures\n")

	_, token, _, err := eng.ConnectAgent("", "Reader", "Codex", "Local",
		[]*agentdropv1.AgentScope{{Path: "Shared", Permission: "Read"}}, "1h", "")
	if err != nil {
		t.Fatalf("ConnectAgent: %v", err)
	}
	srv := NewServer(eng, ydoc.NewManager())
	endpoint, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer srv.Close(ctx)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: &http.Client{Transport: bearer(token)},
	}, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer session.Close()

	call := func(name string, args map[string]any) (string, bool) {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var out strings.Builder
		for _, c := range res.Content {
			if text, ok := c.(*mcp.TextContent); ok {
				out.WriteString(text.Text)
			}
		}
		return out.String(), res.IsError
	}

	// The granted folder works.
	if out, failed := call("drive_read", map[string]any{"path": openFile}); failed || !strings.Contains(out, "mangosteen") {
		t.Fatalf("granted read failed: %s", out)
	}
	if out, failed := call("drive_search", map[string]any{"query": "mangosteen"}); failed || !strings.Contains(out, "plan.md") {
		t.Fatalf("granted search failed: %s", out)
	}

	// Nothing from the other folder is returned by any tool.
	for _, probe := range []struct {
		tool string
		args map[string]any
	}{
		{"drive_list", map[string]any{}},
		{"drive_search", map[string]any{"query": "zebrafinch"}},
		{"drive_search", map[string]any{"query": "zebrafinch", "folder": privateID}},
		{"drive_read", map[string]any{"path": privateFile}},
		{"drive_read", map[string]any{"path": "payroll.md"}},
		{"drive_status", map[string]any{"path": privateFile}},
		{"context_get", map[string]any{"target": "salary"}},
		{"assignments_list", map[string]any{}},
	} {
		out, _ := call(probe.tool, probe.args)
		for _, secret := range []string{"zebrafinch", "payroll", "Finance"} {
			if strings.Contains(out, secret) {
				t.Errorf("%s %v leaked %q: %s", probe.tool, probe.args, secret, out)
			}
		}
	}

	// A read-only token cannot change anything.
	for _, probe := range []struct {
		tool string
		args map[string]any
	}{
		{"drive_write", map[string]any{"folder_id": openID, "path": "new.md", "content": "x"}},
		{"drive_write", map[string]any{"folder_id": privateID, "path": "new.md", "content": "x"}},
		{"branch_create", map[string]any{"name": "b", "folder": openID}},
		{"assignment_update", map[string]any{"id": "asg_unknown", "status": "needs_review"}},
		{"doc_append", map[string]any{"doc_id": "doc_unknown", "markdown": "x"}},
	} {
		if out, failed := call(probe.tool, probe.args); !failed {
			t.Errorf("%s %v should be refused, got: %s", probe.tool, probe.args, out)
		}
	}
}

func TestScopeMatching(t *testing.T) {
	c := &caller{
		folders: []*agentdropv1.SharedFolder{{Id: "fld_1", Name: "Marketing"}},
		scopes:  []*agentdropv1.AgentScope{{Path: "/Marketing/public", Permission: "Read"}},
	}
	for path, want := range map[string]bool{
		"public":                 true,
		"public/a.md":            true,
		"publicity/a.md":         false,
		"private/a.md":           false,
		"public/../private/a.md": false,
		"":                       false,
	} {
		if got := c.can(needRead, "fld_1", path); got != want {
			t.Errorf("can(read, %q) = %v, want %v", path, got, want)
		}
	}
	if c.can(needWrite, "fld_1", "public/a.md") {
		t.Error("Read permission must not allow writes")
	}
	empty := &caller{folders: c.folders, scopes: []*agentdropv1.AgentScope{{Path: "", Permission: "Write"}}}
	if empty.can(needRead, "fld_1", "public/a.md") {
		t.Error("an empty scope path must grant nothing")
	}
}
