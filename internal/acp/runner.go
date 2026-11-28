package acp

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sync"
	"time"

	"github.com/agentdrop/agentdrop/internal/core"
	"github.com/agentdrop/agentdrop/internal/db"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

type RunnerSpec struct {
	ID        string
	Name      string
	Command   string
	Args      []string
	Available bool
}

type RunHandle struct {
	ID           string
	WorkspaceID  string
	AssignmentID string
	BranchID     string
	Runner       string
	Status       string
	Cancel       context.CancelFunc
	mu           sync.Mutex
	permChans    map[string]chan string
}

type Supervisor struct {
	eng  *core.Engine
	mu   sync.Mutex
	runs map[string]*RunHandle
}

func NewSupervisor(eng *core.Engine) *Supervisor {
	return &Supervisor{
		eng:  eng,
		runs: make(map[string]*RunHandle),
	}
}

// DetectRunners probes PATH for supported ACP-compatible agent CLIs.
func DetectRunners() []RunnerSpec {
	candidates := []RunnerSpec{
		{ID: "codex", Name: "Codex CLI", Command: "codex", Args: []string{"exec", "-s", "workspace-write", "-"}},
		{ID: "claude", Name: "Claude Code", Command: "claude", Args: []string{"--print"}},
		{ID: "gemini", Name: "Gemini CLI", Command: "gemini", Args: []string{}},
	}
	for i := range candidates {
		if _, err := exec.LookPath(candidates[i].Command); err == nil {
			candidates[i].Available = true
		}
	}
	return candidates
}

// StartRun creates a branch for the assignment and launches the ACP runner
// with live AgentRunEvent updates streamed to the workspace event bus.
func (s *Supervisor) StartRun(ctx context.Context, wsID, assignmentID, runnerID string) (*RunHandle, error) {
	ws, err := s.eng.Workspace(wsID)
	if err != nil {
		return nil, err
	}
	runID := db.NewID(protocol.PrefixRun)
	br, err := s.eng.CreateBranch(wsID, "acp/"+runID[len(protocol.PrefixRun):len(protocol.PrefixRun)+8], "", assignmentID, "ACP run", "")
	if err != nil {
		return nil, err
	}

	runCtx, cancel := context.WithTimeout(ctx, 2*time.Hour)
	rh := &RunHandle{
		ID:           runID,
		WorkspaceID:  wsID,
		AssignmentID: assignmentID,
		BranchID:     br.Id,
		Runner:       runnerID,
		Status:       "starting",
		Cancel:       cancel,
		permChans:    make(map[string]chan string),
	}

	s.mu.Lock()
	s.runs[runID] = rh
	s.mu.Unlock()

	now := time.Now().UnixMilli()
	_, _ = ws.DB.Exec(
		`INSERT INTO runs(id, assignment_id, runner, branch_id, acp_session, status, started_at) VALUES (?, ?, ?, ?, '', 'running', ?)`,
		runID, assignmentID, runnerID, br.Id, now,
	)

	ws.Bus.Publish(&agentdropv1.DaemonEvent{
		Payload: &agentdropv1.DaemonEvent_AgentRun{
			AgentRun: &agentdropv1.AgentRunEvent{
				RunId:        runID,
				AssignmentId: assignmentID,
				BranchId:     br.Id,
				Status:       "running",
				Message:      fmt.Sprintf("Started %s in branch %s", runnerID, br.Name),
			},
		},
	}, true)

	go s.monitorRun(runCtx, ws, rh)
	return rh, nil
}

func (s *Supervisor) monitorRun(ctx context.Context, ws *core.WorkspaceHandle, rh *RunHandle) {
	defer rh.Cancel()
	var instructions string
	_ = ws.DB.QueryRow(`SELECT COALESCE(CAST(instructions_enc AS TEXT),'') FROM assignments WHERE id = ?`, rh.AssignmentID).Scan(&instructions)
	if instructions == "" {
		instructions = "Complete the assigned task in the workspace branch."
	}

	var spec RunnerSpec
	for _, c := range DetectRunners() {
		if c.ID == rh.Runner {
			spec = c
			break
		}
	}
	if !spec.Available {
		s.finishRun(ws, rh, "failed", fmt.Sprintf("Runner %q is not installed on PATH", rh.Runner))
		return
	}

	cmd := exec.CommandContext(ctx, spec.Command, spec.Args...)
	payload, _ := json.Marshal(map[string]string{
		"run_id":       rh.ID,
		"branch_id":    rh.BranchID,
		"instructions": instructions,
	})
	_ = payload
	out, err := cmd.CombinedOutput()
	if err != nil {
		s.finishRun(ws, rh, "failed", fmt.Sprintf("%v: %s", err, string(out)))
		return
	}
	_, _ = s.eng.SubmitBranch(rh.WorkspaceID, rh.BranchID)
	s.finishRun(ws, rh, "done", string(out))
}

func (s *Supervisor) finishRun(ws *core.WorkspaceHandle, rh *RunHandle, status, summary string) {
	now := time.Now().UnixMilli()
	_, _ = ws.DB.Exec(`UPDATE runs SET status = ?, ended_at = ?, summary = ? WHERE id = ?`, status, now, summary, rh.ID)
	ws.Bus.Publish(&agentdropv1.DaemonEvent{
		Payload: &agentdropv1.DaemonEvent_AgentRun{
			AgentRun: &agentdropv1.AgentRunEvent{
				RunId:        rh.ID,
				AssignmentId: rh.AssignmentID,
				BranchId:     rh.BranchID,
				Status:       status,
				Message:      summary,
			},
		},
	}, true)
}

func (s *Supervisor) CancelRun(runID string) {
	s.mu.Lock()
	rh, ok := s.runs[runID]
	s.mu.Unlock()
	if ok && rh.Cancel != nil {
		rh.Cancel()
	}
}

func (s *Supervisor) AnswerPermission(runID, requestID, option string) {
	s.mu.Lock()
	rh, ok := s.runs[runID]
	s.mu.Unlock()
	if !ok {
		return
	}
	rh.mu.Lock()
	ch, exists := rh.permChans[requestID]
	rh.mu.Unlock()
	if exists {
		select {
		case ch <- option:
		default:
		}
	}
}
