package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agentdrop/agentdrop/internal/relay"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := relay.Config{
		ListenAddr:   envOr("RELAY_LISTEN", ":8443"),
		DatabaseURL:  envOr("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/agentdrop?sslmode=disable"),
		AuthProvider: envOr("AUTH", "clerk"),
		ClerkJWKSURL: os.Getenv("CLERK_JWKS_URL"),
		OIDCIssuer:   os.Getenv("OIDC_ISSUER"),
		RelayURL:     os.Getenv("RELAY_URL"),
	}

	srv, err := relay.New(ctx, cfg)
	if err != nil {
		log.Fatalf("relay init: %v", err)
	}

	go func() {
		log.Printf("agentdrop-relay listening on %s (auth=%s)", cfg.ListenAddr, cfg.AuthProvider)
		if err := srv.Start(); err != nil {
			log.Printf("relay stopped: %v", err)
		}
	}()

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Close(shutCtx)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
