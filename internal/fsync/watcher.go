package fsync

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/zeebo/blake3"
)

type ChangeHandler func(ctx context.Context, absPath, relPath string, data []byte) error

type Watcher struct {
	root    string
	ignore  *IgnoreMatcher
	onWrite ChangeHandler

	mu          sync.Mutex
	recentHash  map[string][32]byte // relPath -> hash written by daemon (suppresses echo)
	pending     map[string]*time.Timer
}

func NewWatcher(root string, ignore *IgnoreMatcher, onWrite ChangeHandler) *Watcher {
	if ignore == nil {
		ignore = NewIgnoreMatcher()
	}
	return &Watcher{
		root:       root,
		ignore:     ignore,
		onWrite:    onWrite,
		recentHash: make(map[string][32]byte),
		pending:    make(map[string]*time.Timer),
	}
}

// WriteFile atomically writes data to relPath under root (using tmp + rename)
// and records the hash so the watcher ignores its own write echo.
func (w *Watcher) WriteFile(relPath string, data []byte) error {
	target := filepath.Join(w.root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	sum := blake3.Sum256(data)
	w.mu.Lock()
	w.recentHash[filepath.ToSlash(relPath)] = sum
	w.mu.Unlock()

	tmp := target + ".agentdrop.tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func (w *Watcher) Run(ctx context.Context) error {
	if err := os.MkdirAll(w.root, 0o755); err != nil {
		return err
	}
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer fsw.Close()

	_ = filepath.WalkDir(w.root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(w.root, p)
			if rel != "." && w.ignore.Match(rel) {
				return filepath.SkipDir
			}
			_ = fsw.Add(p)
		}
		return nil
	})

	rescan := time.NewTicker(5 * time.Minute)
	defer rescan.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-fsw.Events:
			if !ok {
				return nil
			}
			if ev.Has(fsnotify.Create) {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					rel, _ := filepath.Rel(w.root, ev.Name)
					if !w.ignore.Match(rel) {
						_ = fsw.Add(ev.Name)
					}
					continue
				}
			}
			if ev.Has(fsnotify.Write) || ev.Has(fsnotify.Create) {
				w.scheduleDebounce(ctx, ev.Name)
			}
		case <-rescan.C:
			w.fullRescan(ctx)
		case <-fsw.Errors:
		}
	}
}

func (w *Watcher) scheduleDebounce(ctx context.Context, absPath string) {
	rel, err := filepath.Rel(w.root, absPath)
	if err != nil {
		return
	}
	relSlash := filepath.ToSlash(rel)
	if strings.HasSuffix(relSlash, ".agentdrop.tmp") || w.ignore.Match(relSlash) {
		return
	}

	w.mu.Lock()
	if t, ok := w.pending[relSlash]; ok {
		t.Stop()
	}
	w.pending[relSlash] = time.AfterFunc(500*time.Millisecond, func() {
		w.processFile(ctx, absPath, relSlash)
	})
	w.mu.Unlock()
}

func (w *Watcher) processFile(ctx context.Context, absPath, relSlash string) {
	data, err := readWithLockedRetry(absPath, 3)
	if err != nil {
		return
	}
	sum := blake3.Sum256(data)
	w.mu.Lock()
	prev, seen := w.recentHash[relSlash]
	if seen && prev == sum {
		w.mu.Unlock()
		return
	}
	w.recentHash[relSlash] = sum
	w.mu.Unlock()

	if w.onWrite != nil {
		_ = w.onWrite(ctx, absPath, relSlash, data)
	}
}

func (w *Watcher) fullRescan(ctx context.Context) {
	_ = filepath.WalkDir(w.root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(w.root, p)
		if rerr != nil || w.ignore.Match(rel) {
			return nil
		}
		w.processFile(ctx, p, filepath.ToSlash(rel))
		return nil
	})
}

func readWithLockedRetry(path string, attempts int) ([]byte, error) {
	var lastErr error
	for i := 0; i < attempts; i++ {
		b, err := os.ReadFile(path)
		if err == nil {
			return b, nil
		}
		lastErr = err
		time.Sleep(time.Duration(100*(i+1)) * time.Millisecond)
	}
	return nil, lastErr
}
