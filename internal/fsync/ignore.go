package fsync

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

var defaultIgnores = []string{
	".DS_Store",
	"Thumbs.db",
	"~$*",
	"*.tmp",
	".git",
	"node_modules",
	".venv",
	"__pycache__",
}

type IgnoreMatcher struct {
	patterns []string
}

func NewIgnoreMatcher(extraPatterns ...string) *IgnoreMatcher {
	patterns := make([]string, 0, len(defaultIgnores)+len(extraPatterns))
	patterns = append(patterns, defaultIgnores...)
	for _, p := range extraPatterns {
		p = strings.TrimSpace(p)
		if p != "" && !strings.HasPrefix(p, "#") {
			patterns = append(patterns, p)
		}
	}
	return &IgnoreMatcher{patterns: patterns}
}

func LoadIgnoreFile(path string) (*IgnoreMatcher, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewIgnoreMatcher(), nil
		}
		return nil, err
	}
	defer f.Close()

	var extra []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		extra = append(extra, strings.TrimSuffix(line, "/"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return NewIgnoreMatcher(extra...), nil
}

// Match returns true if relPath (slash-separated) should be ignored.
func (m *IgnoreMatcher) Match(relPath string) bool {
	norm := filepath.ToSlash(relPath)
	segs := strings.Split(norm, "/")
	base := segs[len(segs)-1]

	for _, p := range m.patterns {
		p = strings.TrimSuffix(p, "/")
		if p == "" {
			continue
		}
		if strings.Contains(p, "/") {
			if ok, _ := filepath.Match(p, norm); ok {
				return true
			}
			continue
		}
		if ok, _ := filepath.Match(p, base); ok {
			return true
		}
		for _, seg := range segs {
			if ok, _ := filepath.Match(p, seg); ok {
				return true
			}
		}
	}
	return false
}
