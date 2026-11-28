package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/agentdrop/agentdrop/internal/core"
	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1/agentdropv1connect"
	"github.com/agentdrop/agentdrop/internal/ydoc"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

type Server struct {
	eng        *core.Engine
	docs       *ydoc.Manager
	httpServer *http.Server
	listenAddr string
	onShutdown func()
}

func NewServer(eng *core.Engine, docs *ydoc.Manager, sessionToken string, onShutdown func()) (*Server, error) {
	s := &Server{
		eng:        eng,
		docs:       docs,
		onShutdown: onShutdown,
	}

	mux := http.NewServeMux()
	h := &handlers{srv: s}

	paths := []func() (string, http.Handler){
		func() (string, http.Handler) { return agentdropv1connect.NewSessionServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewWorkspaceServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewMemberServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewFolderServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewFileServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewTransferServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewAssignmentServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewBranchServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewAgentServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewDocServiceHandler(&docHandler{srv: s}) },
		func() (string, http.Handler) { return agentdropv1connect.NewSearchServiceHandler(h) },
		func() (string, http.Handler) { return agentdropv1connect.NewAuditServiceHandler(&auditHandler{srv: s}) },
		func() (string, http.Handler) { return agentdropv1connect.NewSettingsServiceHandler(&settingsHandler{srv: s}) },
		func() (string, http.Handler) { return agentdropv1connect.NewNotificationServiceHandler(&notificationHandler{srv: s}) },
		func() (string, http.Handler) { return agentdropv1connect.NewEventServiceHandler(h) },
	}
	for _, reg := range paths {
		p, handler := reg()
		mux.Handle(p, handler)
	}

	if docs != nil {
		mux.HandleFunc("/docs/", func(w http.ResponseWriter, r *http.Request) {
			docID := strings.TrimPrefix(r.URL.Path, "/docs/")
			if docID == "" {
				http.Error(w, "missing doc id", http.StatusBadRequest)
				return
			}
			ws, err := eng.Workspace(r.URL.Query().Get("ws"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			docs.ServeWS(w, r, ws.DB, docID, eng.DeviceID(), eng.UserID())
		})
	}

	s.httpServer = &http.Server{
		Handler:           AuthAndOriginMiddleware(sessionToken, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return s, nil
}

func (s *Server) Start(listen string) (string, error) {
	if listen == "" {
		listen = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return "", err
	}
	s.listenAddr = ln.Addr().String()
	go func() {
		_ = s.httpServer.Serve(ln)
	}()
	return "http://" + s.listenAddr, nil
}

func (s *Server) Close(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

type handlers struct {
	srv *Server
}

// --- SessionService ---

func (h *handlers) GetStatus(ctx context.Context, req *connect.Request[agentdropv1.GetStatusRequest]) (*connect.Response[agentdropv1.GetStatusResponse], error) {
	_, activeWS := h.srv.eng.ListWorkspaces()
	settings, _ := h.srv.eng.GetSettings(activeWS)
	relayURL := protocol.DefaultRelayURL
	if settings != nil && settings.RelayUrl != "" {
		relayURL = settings.RelayUrl
	}
	return connect.NewResponse(&agentdropv1.GetStatusResponse{
		SignedIn:          h.srv.eng.UserID() != "usr_local",
		UserId:            h.srv.eng.UserID(),
		UserName:          h.srv.eng.UserName(),
		UserEmail:         h.srv.eng.UserEmail(),
		DeviceId:          h.srv.eng.DeviceID(),
		DaemonVersion:     protocol.DaemonVersion,
		Protocol:          protocol.ProtocolVersion,
		RelayOnline:       false,
		ActiveWorkspaceId: activeWS,
		RelayUrl:          relayURL,
	}), nil
}

func (h *handlers) StartSignIn(ctx context.Context, req *connect.Request[agentdropv1.StartSignInRequest]) (*connect.Response[agentdropv1.StartSignInResponse], error) {
	relayURL := req.Msg.RelayUrl
	if relayURL == "" {
		relayURL = protocol.DefaultRelayURL
	}
	return connect.NewResponse(&agentdropv1.StartSignInResponse{
		DeviceCode:      "dc_local",
		UserCode:        "ADRP-4829",
		VerificationUrl: strings.TrimSuffix(relayURL, "/") + "/activate?code=ADRP-4829",
		ExpiresInSec:    600,
		IntervalSec:     5,
	}), nil
}

func (h *handlers) PollSignIn(ctx context.Context, req *connect.Request[agentdropv1.PollSignInRequest]) (*connect.Response[agentdropv1.PollSignInResponse], error) {
	return connect.NewResponse(&agentdropv1.PollSignInResponse{
		Status:    "pending",
		UserId:    h.srv.eng.UserID(),
		UserName:  h.srv.eng.UserName(),
		UserEmail: h.srv.eng.UserEmail(),
		DeviceId:  h.srv.eng.DeviceID(),
	}), nil
}

func (h *handlers) SignOut(ctx context.Context, req *connect.Request[agentdropv1.SignOutRequest]) (*connect.Response[agentdropv1.SignOutResponse], error) {
	return connect.NewResponse(&agentdropv1.SignOutResponse{}), nil
}

func (h *handlers) Shutdown(ctx context.Context, req *connect.Request[agentdropv1.ShutdownRequest]) (*connect.Response[agentdropv1.ShutdownResponse], error) {
	if h.srv.onShutdown != nil {
		go func() {
			time.Sleep(50 * time.Millisecond)
			h.srv.onShutdown()
		}()
	}
	return connect.NewResponse(&agentdropv1.ShutdownResponse{}), nil
}

func (h *handlers) PowerEvent(ctx context.Context, req *connect.Request[agentdropv1.PowerEventRequest]) (*connect.Response[agentdropv1.PowerEventResponse], error) {
	return connect.NewResponse(&agentdropv1.PowerEventResponse{}), nil
}

// --- EventService ---

func (h *handlers) Subscribe(ctx context.Context, req *connect.Request[agentdropv1.SubscribeRequest], stream *connect.ServerStream[agentdropv1.DaemonEvent]) error {
	ws, err := h.srv.eng.Workspace(req.Msg.WorkspaceId)
	if err != nil {
		return connect.NewError(connect.CodeNotFound, err)
	}
	backlog, resync, ch, cancel := ws.Bus.Subscribe(req.Msg.FromCursor)
	defer cancel()

	if resync {
		if err := stream.Send(&agentdropv1.DaemonEvent{
			Cursor:         ws.Bus.Cursor(),
			ResyncRequired: true,
		}); err != nil {
			return err
		}
		return nil
	}

	for _, ev := range backlog {
		if err := stream.Send(ev); err != nil {
			return err
		}
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-ch:
			if !ok {
				return nil
			}
			if err := stream.Send(ev); err != nil {
				return fmt.Errorf("send event: %w", err)
			}
		}
	}
}
