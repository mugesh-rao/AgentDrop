package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
)

func TestInfrastructureConfigAndConnectionTests(t *testing.T) {
	eng, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()

	// Mock relay & JWKS servers
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"keys":[{"kty":"RSA","kid":"k1"}]}`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	done := true
	mode := "remote"
	auth := "clerk"
	pk := "pk_test_123"
	sk := "sk_test_supersecret_value"
	jwks := ts.URL + "/jwks.json"
	relay := ts.URL
	sp := "r2"
	s3ep := ts.URL
	s3bkt := "my-r2-bucket"
	s3ak := "AKIA_TEST"
	s3sk := "SECRET_TEST"

	cfg, err := eng.SaveInfrastructureConfig(&agentdropv1.SaveInfrastructureConfigRequest{
		OnboardingCompleted: &done,
		Mode:                &mode,
		AuthProvider:        &auth,
		ClerkPublishableKey: &pk,
		ClerkJwksUrl:        &jwks,
		ClerkSecretKey:      &sk,
		RelayUrl:            &relay,
		StorageProvider:     &sp,
		S3Endpoint:          &s3ep,
		S3Bucket:            &s3bkt,
		S3AccessKeyId:       &s3ak,
		S3SecretAccessKey:   &s3sk,
	})
	if err != nil {
		t.Fatalf("SaveInfrastructureConfig: %v", err)
	}
	if !cfg.OnboardingCompleted || !cfg.HasClerkSecretKey || !cfg.HasS3Credentials {
		t.Fatalf("expected flags true, got %+v", cfg)
	}

	// Test connections
	resRelay := eng.TestServiceConnection(context.Background(), &agentdropv1.TestServiceConnectionRequest{Service: "relay", RelayUrl: relay})
	if !resRelay.Ok {
		t.Fatalf("relay test failed: %+v", resRelay)
	}
	resClerk := eng.TestServiceConnection(context.Background(), &agentdropv1.TestServiceConnectionRequest{Service: "clerk", ClerkJwksUrl: jwks})
	if !resClerk.Ok {
		t.Fatalf("clerk test failed: %+v", resClerk)
	}
	resStorage := eng.TestServiceConnection(context.Background(), &agentdropv1.TestServiceConnectionRequest{Service: "storage", StorageProvider: "r2", S3Endpoint: s3ep, S3Bucket: s3bkt})
	if !resStorage.Ok {
		t.Fatalf("storage test failed: %+v", resStorage)
	}
}
