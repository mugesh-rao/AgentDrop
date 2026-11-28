package guard

import "testing"

func TestScanSecrets(t *testing.T) {
	content := []byte("normal line\nAWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE\n")
	findings := ScanSecrets(content, nil)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}
	if findings[0].Rule != "aws-access-key-id" || findings[0].Line != 2 {
		t.Fatalf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckBloat(t *testing.T) {
	if err := CheckBloat("src/node_modules/pkg/index.js", 100, 0); err == nil {
		t.Fatal("expected node_modules to be blocked")
	}
	if err := CheckBloat("docs/spec.md", 1024, 0); err != nil {
		t.Fatalf("unexpected error for normal file: %v", err)
	}
}

func TestCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker()
	if err := cb.RecordWrite("tok_1", 100<<20, 10, 0); err != nil {
		t.Fatalf("unexpected trip: %v", err)
	}
	if err := cb.RecordWrite("tok_1", 450<<20, 1, 0); err == nil {
		t.Fatal("expected circuit breaker to trip over 500MB")
	}
	if !cb.IsTripped("tok_1") {
		t.Fatal("expected IsTripped true")
	}
	cb.Reset("tok_1")
	if cb.IsTripped("tok_1") {
		t.Fatal("expected IsTripped false after Reset")
	}
}
