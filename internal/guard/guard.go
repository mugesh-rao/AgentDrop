package guard

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Finding struct {
	Rule   string
	Line   int
	Detail string
}

type secretRule struct {
	name    string
	pattern *regexp.Regexp
}

var defaultSecretRules = []secretRule{
	{name: "aws-access-key-id", pattern: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{name: "github-token", pattern: regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{36,}\b`)},
	{name: "stripe-secret-key", pattern: regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[0-9a-zA-Z]{24,}\b`)},
	{name: "slack-token", pattern: regexp.MustCompile(`\bxox[baprs]-[0-9a-zA-Z-]{10,48}\b`)},
	{name: "openai-api-key", pattern: regexp.MustCompile(`\bsk-(?:proj-)?[A-Za-z0-9_-]{32,}\b`)},
	{name: "private-key-header", pattern: regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY-----`)},
	{name: "agentdrop-token", pattern: regexp.MustCompile(`\badk_(?:agt|usr|inv)_[A-Za-z0-9_-]{16,}\b`)},
}

// ScanSecrets scans text content line-by-line for leaked credentials.
func ScanSecrets(content []byte, allowList map[string]bool) []Finding {
	lines := strings.Split(string(content), "\n")
	var findings []Finding
	for i, line := range lines {
		for _, r := range defaultSecretRules {
			if allowList != nil && allowList[r.name] {
				continue
			}
			if r.pattern.MatchString(line) {
				findings = append(findings, Finding{
					Rule:   r.name,
					Line:   i + 1,
					Detail: fmt.Sprintf("matched %s on line %d", r.name, i+1),
				})
			}
		}
	}
	return findings
}

var bloatDirSegments = map[string]bool{
	"node_modules": true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	"target":       true,
	".next":        true,
	"dist":         true,
	"build":        true,
}

const DefaultMaxAgentFileBytes int64 = 5 << 30 // 5 GB

// CheckBloat rejects agent writes to build caches/dependency dirs or oversized files.
func CheckBloat(relPath string, sizeBytes int64, maxFileBytes int64) error {
	if maxFileBytes <= 0 {
		maxFileBytes = DefaultMaxAgentFileBytes
	}
	if sizeBytes > maxFileBytes {
		return fmt.Errorf("bloat blocker: file %q (%d bytes) exceeds limit (%d bytes)", relPath, sizeBytes, maxFileBytes)
	}
	norm := filepath.ToSlash(relPath)
	for _, seg := range strings.Split(norm, "/") {
		if bloatDirSegments[seg] {
			return fmt.Errorf("bloat blocker: path %q is inside blocked directory %q", relPath, seg)
		}
	}
	return nil
}

type tokenWindow struct {
	events []windowEvent
	tripped bool
}

type windowEvent struct {
	at      time.Time
	bytes   int64
	files   int
	deletes int
}

// CircuitBreaker pauses an agent token if it writes > 500 MB, > 2000 files,
// or deletes > 50 files in a 10-minute sliding window.
type CircuitBreaker struct {
	mu          sync.Mutex
	window      time.Duration
	maxBytes    int64
	maxFiles    int
	maxDeletes  int
	byTokenHash map[string]*tokenWindow
}

func NewCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{
		window:      10 * time.Minute,
		maxBytes:    500 << 20, // 500 MB
		maxFiles:    2000,
		maxDeletes:  50,
		byTokenHash: make(map[string]*tokenWindow),
	}
}

func (cb *CircuitBreaker) RecordWrite(tokenKey string, bytesWritten int64, filesCount int, deletesCount int) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	w, ok := cb.byTokenHash[tokenKey]
	if !ok {
		w = &tokenWindow{}
		cb.byTokenHash[tokenKey] = w
	}
	if w.tripped {
		return fmt.Errorf("circuit breaker tripped: agent token paused until resumed by a workspace member")
	}

	cutoff := now.Add(-cb.window)
	kept := w.events[:0]
	var totalBytes int64
	var totalFiles, totalDeletes int
	for _, ev := range w.events {
		if ev.at.After(cutoff) {
			kept = append(kept, ev)
			totalBytes += ev.bytes
			totalFiles += ev.files
			totalDeletes += ev.deletes
		}
	}
	kept = append(kept, windowEvent{
		at:      now,
		bytes:   bytesWritten,
		files:   filesCount,
		deletes: deletesCount,
	})
	w.events = kept

	totalBytes += bytesWritten
	totalFiles += filesCount
	totalDeletes += deletesCount

	if totalBytes > cb.maxBytes || totalFiles > cb.maxFiles || totalDeletes > cb.maxDeletes {
		w.tripped = true
		return fmt.Errorf("circuit breaker tripped: exceeded 10m safety threshold (bytes=%d, files=%d, deletes=%d)", totalBytes, totalFiles, totalDeletes)
	}
	return nil
}

func (cb *CircuitBreaker) Reset(tokenKey string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	delete(cb.byTokenHash, tokenKey)
}

func (cb *CircuitBreaker) IsTripped(tokenKey string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	w, ok := cb.byTokenHash[tokenKey]
	return ok && w.tripped
}
