package mcpserver

import (
	"context"
	"errors"
	"path"
	"slices"
	"sort"
	"strings"

	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/proto"
)

// Every tool must go through this file. A token only reaches the folders listed
// in its scopes, and anything not explicitly allowed is refused.

type need int

const (
	needRead need = iota
	needAppend
	needWrite
	needBranch
)

var errNoAccess = errors.New("this agent token does not have access to that file or folder")

type caller struct {
	agentID string
	scopes  []*agentdropv1.AgentScope
	folders []*agentdropv1.SharedFolder
}

// caller identifies the agent from the token on this request.
func (s *Server) caller(req *mcp.CallToolRequest) (*caller, error) {
	if req == nil || req.Extra == nil || req.Extra.Header == nil {
		return nil, errNoAccess
	}
	token, ok := strings.CutPrefix(req.Extra.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return nil, errNoAccess
	}
	agentID, scopes, err := s.eng.ValidateAgentToken("", token)
	if err != nil {
		return nil, err
	}
	snap, err := s.eng.GetSnapshot("")
	if err != nil {
		return nil, err
	}
	return &caller{agentID: agentID, scopes: scopes, folders: snap.Folders}, nil
}

func permits(permission string, n need) bool {
	switch permission {
	case "Read":
		return n == needRead
	case "Append":
		return n == needRead || n == needAppend
	case "Write":
		return true
	case "Branch only":
		return n == needRead || n == needBranch
	default:
		return false
	}
}

// can reports whether a scope grants n on relPath inside a folder. A scope path is
// a folder name or ID, optionally followed by "/sub/path". An empty relPath means
// the whole folder.
func (c *caller) can(n need, folderID, relPath string) bool {
	idx := slices.IndexFunc(c.folders, func(f *agentdropv1.SharedFolder) bool { return f.Id == folderID })
	if idx < 0 {
		return false
	}
	if relPath != "" && (path.Clean(relPath) != relPath || relPath == ".." || strings.HasPrefix(relPath, "../") || strings.HasPrefix(relPath, "/") || strings.Contains(relPath, `\`)) {
		return false
	}
	for _, scope := range c.scopes {
		if !permits(scope.Permission, n) {
			continue
		}
		folder, prefix, _ := strings.Cut(strings.Trim(scope.Path, "/"), "/")
		if folder == "" || (folder != folderID && folder != c.folders[idx].Name) {
			continue
		}
		if prefix == "" || relPath == prefix || strings.HasPrefix(relPath, prefix+"/") {
			return true
		}
	}
	return false
}

// canSomething reports whether any part of the folder is readable.
func (c *caller) canSomething(folder *agentdropv1.SharedFolder) bool {
	for _, scope := range c.scopes {
		name, _, _ := strings.Cut(strings.Trim(scope.Path, "/"), "/")
		if name != "" && (name == folder.Id || name == folder.Name) && permits(scope.Permission, needRead) {
			return true
		}
	}
	return false
}

// visibleFiles returns only the files the agent may read. Links to source files
// outside its scope are removed so their names do not leak.
func (s *Server) visibleFiles(c *caller) ([]*agentdropv1.DriveFile, error) {
	files, err := s.eng.ListFiles("", "")
	if err != nil {
		return nil, err
	}
	var allowed []*agentdropv1.DriveFile
	ids := map[string]bool{}
	for _, f := range files {
		if c.can(needRead, f.FolderId, f.Path) {
			allowed = append(allowed, f)
			ids[f.Id] = true
		}
	}
	for i, f := range allowed {
		clean := proto.Clone(f).(*agentdropv1.DriveFile)
		clean.SourceDependencies = slices.DeleteFunc(clean.SourceDependencies, func(d *agentdropv1.SourceDependency) bool {
			return !ids[d.Id]
		})
		if len(clean.SourceDependencies) != len(f.SourceDependencies) {
			clean.SourceChangedWarning = ""
		}
		allowed[i] = clean
	}
	return allowed, nil
}

func (s *Server) findFile(c *caller, ref string) (*agentdropv1.DriveFile, error) {
	files, err := s.visibleFiles(c)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if f.Id == ref || f.Path == ref || f.Name == ref {
			return f, nil
		}
	}
	// Same answer for "missing" and "not allowed", so names cannot be probed.
	return nil, errNoAccess
}

func (s *Server) search(ctx context.Context, c *caller, query, folderRef, mode string, limit int) ([]*agentdropv1.SearchHit, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var out []*agentdropv1.SearchHit
	for _, folder := range c.folders {
		if !c.canSomething(folder) || (folderRef != "" && folderRef != folder.Id && folderRef != folder.Name) {
			continue
		}
		hits, err := s.eng.Search(ctx, "", query, folder.Id, mode, 50)
		if err != nil {
			return nil, err
		}
		for _, h := range hits {
			if c.can(needRead, folder.Id, h.Path) {
				out = append(out, h)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// docLocation returns the folder and markdown path of a live doc.
func (s *Server) docLocation(docID string) (folderID, mdPath string, err error) {
	ws, err := s.eng.Workspace("")
	if err != nil {
		return "", "", err
	}
	if err := ws.DB.QueryRow(`SELECT folder_id, md_path FROM docs WHERE id = ? AND deleted_at IS NULL`, docID).
		Scan(&folderID, &mdPath); err != nil {
		return "", "", errNoAccess
	}
	return folderID, mdPath, nil
}

func (s *Server) ownAssignments(c *caller) ([]*agentdropv1.Assignment, error) {
	if c.agentID == "" {
		return nil, errNoAccess
	}
	return s.eng.ListAssignments("", c.agentID, agentdropv1.AssignmentStatus_ASSIGNMENT_STATUS_UNSPECIFIED)
}
