package chunk

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrCorrupt indicates that a chunk's contents do not match its address.
var ErrCorrupt = errors.New("chunk hash mismatch")

// Store stores immutable chunks on disk.
type Store struct {
	root string
	tmp  string
}

// NewStore creates a chunk store. The root and temporary directories must be
// on the same filesystem so Put can publish a completed file with a rename.
func NewStore(root, tmp string) (*Store, error) {
	if root == "" || tmp == "" {
		return nil, errors.New("chunk store requires root and temporary directories")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	tmp, err = filepath.Abs(tmp)
	if err != nil {
		return nil, err
	}
	for _, dir := range []string{root, tmp} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	return &Store{root: root, tmp: tmp}, nil
}

func (s *Store) path(hash Hash) string {
	name := hash.String()
	return filepath.Join(s.root, name[:2], name[2:4], name)
}

// Put stores data and returns its hash. Existing chunks are reused.
func (s *Store) Put(data []byte) (Hash, error) {
	hash := Sum(data)
	dst := s.path(hash)
	info, err := os.Lstat(dst)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return Hash{}, fmt.Errorf("chunk path %q is not a regular file", dst)
		}
		return hash, nil
	case !errors.Is(err, fs.ErrNotExist):
		return Hash{}, err
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return Hash{}, err
	}
	file, err := os.CreateTemp(s.tmp, "chunk-*")
	if err != nil {
		return Hash{}, err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return Hash{}, err
	}

	if err := os.Rename(file.Name(), dst); err != nil {
		// Another writer may have published the same chunk first.
		if _, readErr := s.Get(hash); readErr != nil {
			return Hash{}, err
		}
	}
	return hash, nil
}

// Get reads a chunk and verifies its BLAKE3 hash before returning its data.
func (s *Store) Get(hash Hash) ([]byte, error) {
	data, err := os.ReadFile(s.path(hash))
	if err != nil {
		return nil, err
	}
	if Sum(data) != hash {
		return nil, fmt.Errorf("%w: %s", ErrCorrupt, hash)
	}
	return data, nil
}

// Delete removes a chunk. A missing chunk is already deleted.
func (s *Store) Delete(hash Hash) error {
	err := os.Remove(s.path(hash))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Stats describes the number and total byte size of stored chunk files.
type Stats struct {
	Chunks int64
	Bytes  int64
}

// Stats counts chunk files at their canonical paths without reading their data.
func (s *Store) Stats() (Stats, error) {
	var stats Stats
	err := fs.WalkDir(os.DirFS(s.root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != "." && (!isLowerHex(name, 2) || strings.Count(path, "/") >= 2) {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || !isLowerHex(name, hex.EncodedLen(len(Hash{}))) ||
			path != name[:2]+"/"+name[2:4]+"/"+name {
			return nil
		}
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		stats.Chunks++
		stats.Bytes += info.Size()
		return nil
	})
	return stats, err
}

func isLowerHex(name string, size int) bool {
	if len(name) != size {
		return false
	}
	for _, c := range name {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
