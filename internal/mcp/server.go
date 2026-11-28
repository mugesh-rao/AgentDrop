package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/guard"
	"github.com/agentdrop/agentdrop/internal/ydoc"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	eng        *core.Engine
	docs       *ydoc.Manager
	httpServer *http.Server
	endpoint   string

	rlMu    sync.Mutex
	buckets map[string]*rateBucket
}

type rateBucket struct {
	tokens float64
	last   time.Time
}

type authCtxKey struct{}

type agentContext struct {
	agentID string
	scopes  []*agentdropv1.AgentScope
}

func NewServer(eng *core.Engine, docs *ydoc.Manager) *Server {
	return &Server{
		eng:     eng,
		docs:    docs,
		buckets: make(map[string]*rateBucket),
	}
}

func (s *Server) Start(listen string) (string, error) {
	if listen == "" {
		listen = protocol.DefaultMCPListen
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		// Fall back to an ephemeral loopback port if 3939 is occupied.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", err
		}
	}
	s.endpoint = "http://" + ln.Addr().String() + "/mcp"

	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return s.buildMCPServer()
	}, nil)

	mux := http.NewServeMux()
	mux.Handle("/mcp", s.authMiddleware(handler))

	s.httpServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = s.httpServer.Serve(ln)
	}()
	return s.endpoint, nil
}

func (s *Server) Close(ctx context.Context) error {
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		if !strings.HasPrefix(authz, "Bearer ") {
			http.Error(w, "missing agent bearer token", http.StatusUnauthorized)
			return
		}
		rawTok := strings.TrimPrefix(authz, "Bearer ")
		agentID, scopes, err := s.eng.ValidateAgentToken("", rawTok)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		if !s.allowRate(agentID) {
			http.Error(w, "rate limit exceeded (20 req/s)", http.StatusTooManyRequests)
			return
		}
		ctx := context.WithValue(r.Context(), authCtxKey{}, &agentContext{agentID: agentID, scopes: scopes})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) allowRate(agentID string) bool {
	s.rlMu.Lock()
	defer s.rlMu.Unlock()
	now := time.Now()
	b, ok := s.buckets[agentID]
	if !ok {
		b = &rateBucket{tokens: 20, last: now}
		s.buckets[agentID] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * 20.0
	if b.tokens > 20.0 {
		b.tokens = 20.0
	}
	b.last = now
	if b.tokens < 1.0 {
		return false
	}
	b.tokens -= 1.0
	return true
}

func textResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, v, nil
}

func (s *Server) buildMCPServer() *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "agentdrop",
		Version: protocol.DaemonVersion,
	}, nil)

	type listIn struct {
		Path  string `json:"path,omitempty" jsonschema:"Folder name or path"`
		Depth int    `json:"depth,omitempty" jsonschema:"Max traversal depth"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "drive_list", Description: "List folders and files in the drive"}, func(ctx context.Context, req *mcp.CallToolRequest, in listIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		files, err := s.visibleFiles(c)
		if err != nil {
			return nil, nil, err
		}
		folders := []map[string]string{}
		for _, f := range c.folders {
			if c.canSomething(f) {
				folders = append(folders, map[string]string{"id": f.Id, "name": f.Name, "description": f.Description})
			}
		}
		return textResult(map[string]any{"folders": folders, "files": files})
	})

	type searchIn struct {
		Query  string `json:"query" jsonschema:"Search query"`
		Mode   string `json:"mode,omitempty" jsonschema:"keyword | semantic | hybrid"`
		Folder string `json:"folder,omitempty" jsonschema:"Optional folder ID"`
		Limit  int    `json:"limit,omitempty" jsonschema:"Max hits"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "drive_search", Description: "Search files and docs (hybrid keyword + semantic)"}, func(ctx context.Context, req *mcp.CallToolRequest, in searchIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		hits, err := s.search(ctx, c, in.Query, in.Folder, in.Mode, in.Limit)
		if err != nil {
			return nil, nil, err
		}
		return textResult(hits)
	})

	type readIn struct {
		Path      string `json:"path" jsonschema:"File ID or path"`
		StartLine int    `json:"start_line,omitempty" jsonschema:"1-based start line"`
		EndLine   int    `json:"end_line,omitempty" jsonschema:"1-based end line"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "drive_read", Description: "Read a line-numbered slice of a file"}, func(ctx context.Context, req *mcp.CallToolRequest, in readIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		ws, err := s.eng.Workspace("")
		if err != nil {
			return nil, nil, err
		}
		f, err := s.findFile(c, in.Path)
		if err != nil {
			return nil, nil, err
		}
		if len(f.Versions) == 0 {
			return nil, nil, errors.New("file has no versions")
		}
		data, err := s.eng.ReadVersionBytes(ws, f.Versions[0].Id)
		if err != nil {
			return nil, nil, err
		}
		lines := strings.Split(string(data), "\n")
		start := max(1, in.StartLine)
		end := in.EndLine
		if end <= 0 || end > len(lines) {
			end = len(lines)
		}
		if start > len(lines) {
			start = len(lines)
		}
		var numbered []string
		for i := start; i <= end; i++ {
			numbered = append(numbered, fmt.Sprintf("%d: %s", i, lines[i-1]))
		}
		return textResult(map[string]any{
			"file_id":    f.Id,
			"version_id": f.Versions[0].Id,
			"total":      len(lines),
			"content":    strings.Join(numbered, "\n"),
		})
	})

	type writeIn struct {
		FolderID string `json:"folder_id" jsonschema:"Target folder ID"`
		Path     string `json:"path" jsonschema:"Relative file path"`
		Content  string `json:"content" jsonschema:"Full file content"`
		Note     string `json:"note,omitempty" jsonschema:"Version note"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "drive_write", Description: "Write or update a file. Needs the Write permission on the folder"}, func(ctx context.Context, req *mcp.CallToolRequest, in writeIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		if !c.can(needWrite, in.FolderID, in.Path) {
			if c.can(needBranch, in.FolderID, in.Path) {
				return nil, nil, errors.New("writing to a branch is not available yet, so a 'Branch only' token cannot change files")
			}
			return nil, nil, errNoAccess
		}
		df, err := s.eng.CommitFileBytes(ctx, "", in.FolderID, in.Path, []byte(in.Content), c.agentID, "agent", in.Note, "", "", nil)
		if err != nil {
			return nil, nil, err
		}
		return textResult(df)
	})

	type statusIn struct {
		Path string `json:"path" jsonschema:"File ID or path"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "drive_status", Description: "Get file versions, Planfence freshness, and assignment status"}, func(ctx context.Context, req *mcp.CallToolRequest, in statusIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		f, err := s.findFile(c, in.Path)
		if err != nil {
			return nil, nil, err
		}
		return textResult(f)
	})

	type branchCreateIn struct {
		Name   string `json:"name" jsonschema:"Branch name"`
		Folder string `json:"folder" jsonschema:"Folder ID"`
		Task   string `json:"task,omitempty" jsonschema:"Task description"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "branch_create", Description: "Create a copy-on-write branch for isolated edits"}, func(ctx context.Context, req *mcp.CallToolRequest, in branchCreateIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		if !c.can(needBranch, in.Folder, "") {
			return nil, nil, errNoAccess
		}
		br, err := s.eng.CreateBranch("", in.Name, c.agentID, "", in.Task, in.Folder)
		if err != nil {
			return nil, nil, err
		}
		return textResult(br)
	})

	type branchSubmitIn struct {
		BranchID string `json:"branch_id" jsonschema:"Branch ID"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "branch_submit", Description: "Mark a branch ready for human review"}, func(ctx context.Context, req *mcp.CallToolRequest, in branchSubmitIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		ws, err := s.eng.Workspace("")
		if err != nil {
			return nil, nil, err
		}
		var folderID, owner string
		if err := ws.DB.QueryRow(`SELECT folder_id, COALESCE(agent_id, '') FROM branches WHERE id = ?`, in.BranchID).
			Scan(&folderID, &owner); err != nil || owner != c.agentID || !c.can(needBranch, folderID, "") {
			return nil, nil, errNoAccess
		}
		br, err := s.eng.SubmitBranch("", in.BranchID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(br)
	})

	type assignListIn struct {
		Mine bool `json:"mine,omitempty" jsonschema:"Only assignments for this agent"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "assignments_list", Description: "List the assignments given to this agent"}, func(ctx context.Context, req *mcp.CallToolRequest, in assignListIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		list, err := s.ownAssignments(c)
		if err != nil {
			return nil, nil, err
		}
		return textResult(list)
	})

	type assignUpdateIn struct {
		ID     string `json:"id" jsonschema:"Assignment ID"`
		Status string `json:"status" jsonschema:"in_progress | needs_review | approved | redo"`
		Note   string `json:"note,omitempty" jsonschema:"Update note"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "assignment_update", Description: "Update an assignment status"}, func(ctx context.Context, req *mcp.CallToolRequest, in assignUpdateIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		own, err := s.ownAssignments(c)
		if err != nil {
			return nil, nil, err
		}
		if !slices.ContainsFunc(own, func(a *agentdropv1.Assignment) bool { return a.Id == in.ID }) {
			return nil, nil, errNoAccess
		}
		st := agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_NEEDS_REVIEW
		if in.Status == "in_progress" {
			st = agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_IN_PROGRESS
		}
		a, err := s.eng.UpdateAssignmentStatus("", in.ID, st, in.Note)
		if err != nil {
			return nil, nil, err
		}
		return textResult(a)
	})

	type docReadIn struct {
		DocID string `json:"doc_id" jsonschema:"Doc ID"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "doc_read", Description: "Read a collaborative Doc as Markdown"}, func(ctx context.Context, req *mcp.CallToolRequest, in docReadIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		folderID, mdPath, err := s.docLocation(in.DocID)
		if err != nil || !c.can(needRead, folderID, mdPath) {
			return nil, nil, errNoAccess
		}
		ws, err := s.eng.Workspace("")
		if err != nil {
			return nil, nil, err
		}
		if s.docs == nil {
			return nil, nil, errors.New("docs manager unavailable")
		}
		md, err := s.docs.ExportMarkdown(ws.DB, in.DocID)
		if err != nil {
			return nil, nil, err
		}
		return textResult(map[string]string{"doc_id": in.DocID, "markdown": md})
	})

	type docAppendIn struct {
		DocID    string `json:"doc_id" jsonschema:"Doc ID"`
		Markdown string `json:"markdown" jsonschema:"Markdown to append"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "doc_append", Description: "Append Markdown to a collaborative Doc"}, func(ctx context.Context, req *mcp.CallToolRequest, in docAppendIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		folderID, mdPath, err := s.docLocation(in.DocID)
		if err != nil || !c.can(needAppend, folderID, mdPath) {
			return nil, nil, errNoAccess
		}
		if findings := guard.ScanSecrets([]byte(in.Markdown), nil); len(findings) > 0 {
			return nil, nil, fmt.Errorf("secret scanner blocked this text: %s (line %d)", findings[0].Rule, findings[0].Line)
		}
		ws, err := s.eng.Workspace("")
		if err != nil {
			return nil, nil, err
		}
		if s.docs == nil {
			return nil, nil, errors.New("docs manager unavailable")
		}
		if err := s.docs.ImportMarkdown(ws.DB, in.DocID, in.Markdown, "append"); err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"ok": true, "doc_id": in.DocID})
	})

	type contextIn struct {
		Target string `json:"target" jsonschema:"File path, file ID, or assignment ID"`
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "context_get", Description: "Get a compact context card for a file or assignment"}, func(ctx context.Context, req *mcp.CallToolRequest, in contextIn) (*mcp.CallToolResult, any, error) {
		c, err := s.caller(req)
		if err != nil {
			return nil, nil, err
		}
		hits, err := s.search(ctx, c, in.Target, "", "hybrid", 5)
		if err != nil {
			return nil, nil, err
		}
		assignments, err := s.ownAssignments(c)
		if err != nil {
			return nil, nil, err
		}
		return textResult(map[string]any{"target": in.Target, "passages": hits, "assignments": assignments})
	})

	return srv
}
