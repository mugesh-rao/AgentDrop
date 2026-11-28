package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

var allowedOrigins = map[string]bool{
	"tauri://localhost":      true,
	"http://tauri.localhost": true,
	"https://tauri.localhost": true,
	"http://localhost:5173":  true,
	"http://127.0.0.1:5173":  true,
	"http://localhost:3030":  true,
	"http://127.0.0.1:3030":  true,
}

// AuthAndOriginMiddleware enforces constant-time Bearer session token auth,
// Origin checks (blocking arbitrary web pages), and Host DNS-rebinding defense.
func AuthAndOriginMiddleware(sessionToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !allowedOrigins[origin] {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// DNS-rebinding protection: Host must be loopback.
		host := r.Host
		if host != "" && !strings.HasPrefix(host, "127.0.0.1:") && !strings.HasPrefix(host, "localhost:") && host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}

		// Constant-time Bearer token check (or ?token= for WebSocket).
		tok := ""
		authz := r.Header.Get("Authorization")
		if strings.HasPrefix(authz, "Bearer ") {
			tok = strings.TrimPrefix(authz, "Bearer ")
		} else if qtok := r.URL.Query().Get("token"); qtok != "" && strings.HasPrefix(r.URL.Path, "/docs/") {
			tok = qtok
		}

		if len(tok) == 0 || subtle.ConstantTimeCompare([]byte(tok), []byte(sessionToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
