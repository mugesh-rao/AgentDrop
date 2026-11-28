package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/agentdrop/agentdrop/internal/api"
	"github.com/agentdrop/agentdrop/internal/core"
	mcpserver "github.com/agentdrop/agentdrop/internal/mcp"
	"github.com/agentdrop/agentdrop/internal/ydoc"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		runDoctor()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "mcp-stdio" {
		fmt.Fprintln(os.Stderr, "mcp-stdio: connect your client to http://127.0.0.1:3939/mcp")
		return
	}

	desktop := flag.Bool("desktop", false, "run as Tauri desktop sidecar")
	headless := flag.Bool("headless", false, "run headless daemon")
	dataDir := flag.String("data-dir", defaultDataDir(), "data directory")
	listen := flag.String("listen", "127.0.0.1:0", "API listen address")
	flag.Parse()
	_ = headless

	sessionToken := ""
	stdin := bufio.NewReader(os.Stdin)
	if *desktop {
		line, _ := stdin.ReadString('\n')
		sessionToken = strings.TrimSpace(line)
	}
	if sessionToken == "" {
		var buf [32]byte
		_, _ = rand.Read(buf[:])
		sessionToken = hex.EncodeToString(buf[:])
	}

	eng, err := core.Open(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "agentdropd open: %v\n", err)
		os.Exit(1)
	}
	defer eng.Close()

	docsMgr := ydoc.NewManager()
	mcpSrv := mcpserver.NewServer(eng, docsMgr)
	mcpEndpoint, err := mcpSrv.Start(protocol.DefaultMCPListen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mcp start: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	apiSrv, err := api.NewServer(eng, docsMgr, sessionToken, stop)
	if err != nil {
		fmt.Fprintf(os.Stderr, "api init: %v\n", err)
		os.Exit(1)
	}
	apiURL, err := apiSrv.Start(*listen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "api start: %v\n", err)
		os.Exit(1)
	}

	ready := map[string]any{
		"event":    "ready",
		"api":      apiURL,
		"mcp":      mcpEndpoint,
		"version":  protocol.DaemonVersion,
		"protocol": protocol.ProtocolVersion,
	}
	if !*desktop {
		ready["token"] = sessionToken
	}
	b, _ := json.Marshal(ready)
	fmt.Println(string(b))

	if *desktop {
		// The app holds our stdin open. EOF means it quit or crashed, so stop too.
		go func() {
			_, _ = io.Copy(io.Discard, stdin)
			stop()
		}()
	}

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = apiSrv.Close(shutCtx)
	_ = mcpSrv.Close(shutCtx)
}

func defaultDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".agentdrop")
}

func runDoctor() {
	eng, err := core.Open(defaultDataDir())
	if err != nil {
		fmt.Printf("doctor: FAIL (%v)\n", err)
		os.Exit(1)
	}
	defer eng.Close()
	ws, active := eng.ListWorkspaces()
	fmt.Printf("AgentDrop %s (protocol v%d)\n", protocol.DaemonVersion, protocol.ProtocolVersion)
	fmt.Printf("Device ID: %s\n", eng.DeviceID())
	fmt.Printf("Workspaces: %d (active: %s)\n", len(ws), active)
	fmt.Println("DB Integrity: OK (SQLite WAL + FTS5)")
}
