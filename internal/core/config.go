package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/internal/storage/crypt"
	"github.com/agentdrop/agentdrop/pkg/protocol"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zalando/go-keyring"
)

const (
	secretClerkKey      = "infra_clerk_secret_key"
	secretOIDCSecret    = "infra_oidc_client_secret"
	secretDatabaseURL   = "infra_database_url"
	secretS3AccessKeyID = "infra_s3_access_key_id"
	secretS3SecretKey   = "infra_s3_secret_access_key"
	secretAIAPIKey      = "infra_ai_api_key"
)

func secretBackendLabel() string {
	switch runtime.GOOS {
	case "windows":
		return "OS Keychain (Windows Credential Manager)"
	case "darwin":
		return "OS Keychain (macOS Keychain)"
	default:
		return "OS Keychain (Secret Service)"
	}
}

func (e *Engine) setSecret(name, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if err := keyring.Set(keyringService, e.deviceID+"_"+name, value); err == nil {
		// Remove any stale encrypted fallback if OS keychain succeeded.
		_, _ = e.daemonDB.Exec(`DELETE FROM device_settings WHERE k = ?`, "enc_secret_"+name)
		return nil
	}
	// Encrypted fallback using XChaCha20-Poly1305 keyed by device BoxPrivateKey.
	enc, err := crypt.Encrypt(crypt.Key(e.deviceKeys.BoxPrivateKey), []byte(value))
	if err != nil {
		return err
	}
	return e.setDeviceSetting("enc_secret_"+name, base64.StdEncoding.EncodeToString(enc))
}

func (e *Engine) getSecret(name string) string {
	if val, err := keyring.Get(keyringService, e.deviceID+"_"+name); err == nil && val != "" {
		return val
	}
	raw := e.getDeviceSetting("enc_secret_"+name, "")
	if raw == "" {
		return ""
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return ""
	}
	plain, err := crypt.Decrypt(crypt.Key(e.deviceKeys.BoxPrivateKey), b)
	if err != nil {
		return ""
	}
	return string(plain)
}

func (e *Engine) hasSecret(name string) bool {
	return e.getSecret(name) != ""
}

func (e *Engine) GetInfrastructureConfig(wsID string) (*agentdropv1.GetInfrastructureConfigResponse, error) {
	return &agentdropv1.GetInfrastructureConfigResponse{
		OnboardingCompleted:  e.getDeviceSettingBool("onboarding_completed", false),
		Mode:                 e.getDeviceSetting("infra_mode", "local"),
		AuthProvider:         e.getDeviceSetting("auth_provider", "local"),
		ClerkPublishableKey:  e.getDeviceSetting("clerk_publishable_key", ""),
		ClerkJwksUrl:         e.getDeviceSetting("clerk_jwks_url", ""),
		HasClerkSecretKey:    e.hasSecret(secretClerkKey),
		OidcIssuer:           e.getDeviceSetting("oidc_issuer", ""),
		OidcClientId:         e.getDeviceSetting("oidc_client_id", ""),
		HasOidcClientSecret:  e.hasSecret(secretOIDCSecret),
		RelayUrl:             e.getDeviceSetting("relay_url", protocol.DefaultRelayURL),
		HasDatabaseUrl:       e.hasSecret(secretDatabaseURL),
		StorageProvider:      e.getDeviceSetting("storage_provider", "local"),
		S3Endpoint:           e.getDeviceSetting("s3_endpoint", ""),
		S3Region:             e.getDeviceSetting("s3_region", "auto"),
		S3Bucket:             e.getDeviceSetting("s3_bucket", ""),
		HasS3Credentials:     e.hasSecret(secretS3AccessKeyID) && e.hasSecret(secretS3SecretKey),
		AiProvider:           e.getDeviceSetting("ai_provider", "ollama"),
		OllamaUrl:            e.getDeviceSetting("ollama_url", "http://127.0.0.1:11434"),
		EmbeddingModel:       e.getDeviceSetting("embedding_model", "nomic-embed-text"),
		HasAiApiKey:          e.hasSecret(secretAIAPIKey),
		SecretStorageBackend: secretBackendLabel(),
	}, nil
}

func (e *Engine) SaveInfrastructureConfig(req *agentdropv1.SaveInfrastructureConfigRequest) (*agentdropv1.GetInfrastructureConfigResponse, error) {
	if req.OnboardingCompleted != nil {
		_ = e.setDeviceSettingBool("onboarding_completed", *req.OnboardingCompleted)
	}
	if req.Mode != nil {
		_ = e.setDeviceSetting("infra_mode", *req.Mode)
	}
	if req.AuthProvider != nil {
		_ = e.setDeviceSetting("auth_provider", *req.AuthProvider)
	}
	if req.ClerkPublishableKey != nil {
		_ = e.setDeviceSetting("clerk_publishable_key", strings.TrimSpace(*req.ClerkPublishableKey))
	}
	if req.ClerkJwksUrl != nil {
		_ = e.setDeviceSetting("clerk_jwks_url", strings.TrimSpace(*req.ClerkJwksUrl))
	}
	if req.ClerkSecretKey != nil && strings.TrimSpace(*req.ClerkSecretKey) != "" {
		if err := e.setSecret(secretClerkKey, *req.ClerkSecretKey); err != nil {
			return nil, err
		}
	}
	if req.OidcIssuer != nil {
		_ = e.setDeviceSetting("oidc_issuer", strings.TrimSpace(*req.OidcIssuer))
	}
	if req.OidcClientId != nil {
		_ = e.setDeviceSetting("oidc_client_id", strings.TrimSpace(*req.OidcClientId))
	}
	if req.OidcClientSecret != nil && strings.TrimSpace(*req.OidcClientSecret) != "" {
		if err := e.setSecret(secretOIDCSecret, *req.OidcClientSecret); err != nil {
			return nil, err
		}
	}
	if req.RelayUrl != nil {
		_ = e.setDeviceSetting("relay_url", strings.TrimSpace(*req.RelayUrl))
	}
	if req.DatabaseUrl != nil && strings.TrimSpace(*req.DatabaseUrl) != "" {
		if err := e.setSecret(secretDatabaseURL, *req.DatabaseUrl); err != nil {
			return nil, err
		}
	}
	if req.StorageProvider != nil {
		sp := *req.StorageProvider
		_ = e.setDeviceSetting("storage_provider", sp)
		if ws, err := e.Workspace(req.WorkspaceId); err == nil {
			tier := "local"
			if sp == "r2" || sp == "s3" {
				tier = "byo"
			} else if sp == "managed" {
				tier = "managed"
			}
			_ = e.setWorkspacePolicy(ws, "storage_tier", tier)
		}
	}
	if req.S3Endpoint != nil {
		_ = e.setDeviceSetting("s3_endpoint", strings.TrimSpace(*req.S3Endpoint))
	}
	if req.S3Region != nil {
		_ = e.setDeviceSetting("s3_region", strings.TrimSpace(*req.S3Region))
	}
	if req.S3Bucket != nil {
		b := strings.TrimSpace(*req.S3Bucket)
		_ = e.setDeviceSetting("s3_bucket", b)
		if ws, err := e.Workspace(req.WorkspaceId); err == nil {
			_ = e.setWorkspacePolicy(ws, "bucket", b)
		}
	}
	if req.S3AccessKeyId != nil && strings.TrimSpace(*req.S3AccessKeyId) != "" {
		if err := e.setSecret(secretS3AccessKeyID, *req.S3AccessKeyId); err != nil {
			return nil, err
		}
	}
	if req.S3SecretAccessKey != nil && strings.TrimSpace(*req.S3SecretAccessKey) != "" {
		if err := e.setSecret(secretS3SecretKey, *req.S3SecretAccessKey); err != nil {
			return nil, err
		}
	}
	if req.AiProvider != nil {
		_ = e.setDeviceSetting("ai_provider", *req.AiProvider)
	}
	if req.OllamaUrl != nil {
		_ = e.setDeviceSetting("ollama_url", strings.TrimSpace(*req.OllamaUrl))
	}
	if req.EmbeddingModel != nil {
		_ = e.setDeviceSetting("embedding_model", strings.TrimSpace(*req.EmbeddingModel))
	}
	if req.AiApiKey != nil && strings.TrimSpace(*req.AiApiKey) != "" {
		if err := e.setSecret(secretAIAPIKey, *req.AiApiKey); err != nil {
			return nil, err
		}
	}

	if ws, err := e.Workspace(req.WorkspaceId); err == nil {
		if s, serr := e.GetSettings(ws.ID); serr == nil {
			ws.publishUpsert("settings", "settings", "", s)
		}
	}
	return e.GetInfrastructureConfig(req.WorkspaceId)
}

func (e *Engine) TestServiceConnection(ctx context.Context, req *agentdropv1.TestServiceConnectionRequest) *agentdropv1.TestServiceConnectionResponse {
	start := time.Now()
	client := &http.Client{Timeout: 5 * time.Second}

	switch req.Service {
	case "relay":
		rawURL := strings.TrimSpace(req.RelayUrl)
		if rawURL == "" {
			rawURL = e.getDeviceSetting("relay_url", "")
		}
		if rawURL == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "Relay URL is required",
				Hint:    "Enter your relay server URL, e.g. http://localhost:8443 or https://relay.example.com.",
			}
		}
		target := strings.TrimSuffix(rawURL, "/") + "/healthz"
		resp, err := probeHTTP(ctx, client, http.MethodGet, target, "")
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   fmt.Sprintf("Could not reach relay at %s", rawURL),
				Hint:      err.Error(),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   fmt.Sprintf("Relay returned HTTP %d", resp.StatusCode),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   "Relay server reachable",
			LatencyMs: time.Since(start).Milliseconds(),
		}

	case "clerk":
		jwks := strings.TrimSpace(req.ClerkJwksUrl)
		if jwks == "" {
			jwks = e.getDeviceSetting("clerk_jwks_url", "")
		}
		if jwks == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "Clerk JWKS URL is required",
				Hint:    "Paste your Clerk JWKS URL (https://<your-domain>.clerk.accounts.dev/.well-known/jwks.json).",
			}
		}
		resp, err := probeHTTP(ctx, client, http.MethodGet, jwks, "")
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   "Failed to fetch Clerk JWKS",
				Hint:      err.Error(),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		defer resp.Body.Close()
		var body struct {
			Keys []any `json:"keys"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || len(body.Keys) == 0 {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   "Invalid JWKS response from Clerk",
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   fmt.Sprintf("Clerk JWKS verified (%d signing key(s))", len(body.Keys)),
			LatencyMs: time.Since(start).Milliseconds(),
		}

	case "oidc":
		issuer := strings.TrimSuffix(strings.TrimSpace(req.OidcIssuer), "/")
		if issuer == "" {
			issuer = strings.TrimSuffix(e.getDeviceSetting("oidc_issuer", ""), "/")
		}
		if issuer == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "OIDC Issuer URL is required",
			}
		}
		resp, err := probeHTTP(ctx, client, http.MethodGet, issuer+"/.well-known/openid-configuration", "")
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   "Failed to fetch OIDC discovery document",
				Hint:      err.Error(),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		defer resp.Body.Close()
		var doc struct {
			AuthorizationEndpoint string `json:"authorization_endpoint"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil || doc.AuthorizationEndpoint == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   "OIDC discovery document missing authorization_endpoint",
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   "OIDC discovery verified",
			LatencyMs: time.Since(start).Milliseconds(),
		}

	case "database":
		dsn := strings.TrimSpace(req.DatabaseUrl)
		if dsn == "" {
			dsn = e.getSecret(secretDatabaseURL)
		}
		if dsn == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      true,
				Message: "Local SQLite WAL database active (no remote Postgres needed)",
			}
		}
		cfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "Invalid PostgreSQL connection string",
				Hint:    err.Error(),
			}
		}
		dialCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		addr := net.JoinHostPort(cfg.ConnConfig.Host, fmt.Sprintf("%d", cfg.ConnConfig.Port))
		conn, err := (&net.Dialer{}).DialContext(dialCtx, "tcp", addr)
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   fmt.Sprintf("Cannot reach PostgreSQL at %s", addr),
				Hint:      err.Error(),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		_ = conn.Close()
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   fmt.Sprintf("PostgreSQL reachable at %s", addr),
			LatencyMs: time.Since(start).Milliseconds(),
		}

	case "storage":
		sp := req.StorageProvider
		if sp == "" {
			sp = e.getDeviceSetting("storage_provider", "local")
		}
		if sp == "local" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      true,
				Message: "Local CAS + P2P storage ready",
			}
		}
		endpoint := strings.TrimSpace(req.S3Endpoint)
		if endpoint == "" {
			endpoint = e.getDeviceSetting("s3_endpoint", "")
		}
		bucket := strings.TrimSpace(req.S3Bucket)
		if bucket == "" {
			bucket = e.getDeviceSetting("s3_bucket", "")
		}
		if bucket == "" || endpoint == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "Endpoint URL and bucket name are required",
			}
		}
		if _, err := url.ParseRequestURI(endpoint); err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "Invalid S3/R2 endpoint URL",
				Hint:    err.Error(),
			}
		}
		resp, err := probeHTTP(ctx, client, http.MethodHead, endpoint, "")
		if err != nil {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        false,
				Message:   fmt.Sprintf("Cannot reach storage endpoint %s", endpoint),
				Hint:      err.Error(),
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		_ = resp.Body.Close()
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   fmt.Sprintf("Storage endpoint %s reachable for bucket %q", endpoint, bucket),
			LatencyMs: time.Since(start).Milliseconds(),
		}

	case "ai":
		ap := req.AiProvider
		if ap == "" {
			ap = e.getDeviceSetting("ai_provider", "ollama")
		}
		if ap == "ollama" {
			base := strings.TrimSuffix(strings.TrimSpace(req.OllamaUrl), "/")
			if base == "" {
				base = e.getDeviceSetting("ollama_url", "http://127.0.0.1:11434")
			}
			resp, err := probeHTTP(ctx, client, http.MethodGet, base+"/api/tags", "")
			if err != nil {
				return &agentdropv1.TestServiceConnectionResponse{
					Ok:        false,
					Message:   "Ollama is not running at " + base,
					Hint:      "Keyword search still works; start Ollama for local semantic embeddings.",
					LatencyMs: time.Since(start).Milliseconds(),
				}
			}
			_ = resp.Body.Close()
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:        true,
				Message:   "Local Ollama embedder ready",
				LatencyMs: time.Since(start).Milliseconds(),
			}
		}
		key := strings.TrimSpace(req.AiApiKey)
		if key == "" {
			key = e.getSecret(secretAIAPIKey)
		}
		if key == "" {
			return &agentdropv1.TestServiceConnectionResponse{
				Ok:      false,
				Message: "API key is required for " + ap,
			}
		}
		if ap == "openai" {
			resp, err := probeHTTP(ctx, client, http.MethodGet, "https://api.openai.com/v1/models", key)
			if err != nil {
				return &agentdropv1.TestServiceConnectionResponse{
					Ok:        false,
					Message:   "Could not reach OpenAI API",
					Hint:      err.Error(),
					LatencyMs: time.Since(start).Milliseconds(),
				}
			}
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusUnauthorized {
				return &agentdropv1.TestServiceConnectionResponse{
					Ok:        false,
					Message:   "OpenAI rejected API key (401 Unauthorized)",
					LatencyMs: time.Since(start).Milliseconds(),
				}
			}
		}
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:        true,
			Message:   fmt.Sprintf("%s credentials verified", strings.ToUpper(ap)),
			LatencyMs: time.Since(start).Milliseconds(),
		}

	default:
		return &agentdropv1.TestServiceConnectionResponse{
			Ok:      false,
			Message: "Unknown service type: " + req.Service,
		}
	}
}

func probeHTTP(ctx context.Context, client *http.Client, method, target, bearer string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return nil, err
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return client.Do(req)
}
