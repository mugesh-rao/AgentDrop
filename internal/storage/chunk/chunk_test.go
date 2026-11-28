package chunk

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/iotest"
	"time"
)

func TestSplitSmall(t *testing.T) {
	for _, size := range []int{0, 3, MinSize - 1, MinSize} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			data := bytes.Repeat([]byte{0xab}, size)
			chunks := split(t, bytes.NewReader(data))
			if len(chunks) != 1 {
				t.Fatalf("got %d chunks, want 1", len(chunks))
			}
			got := chunks[0]
			if got.Offset != 0 || !bytes.Equal(got.Data, data) || got.Hash != Sum(data) {
				t.Fatal("chunk does not match input")
			}
		})
	}
}

func TestSplitLarge(t *testing.T) {
	src := make([]byte, 3*MaxSize+MinSize/2)
	rng := rand.New(rand.NewSource(42))
	rng.Read(src)

	chunks := split(t, bytes.NewReader(src))
	if len(chunks) < 4 {
		t.Fatalf("got %d chunks for %d bytes", len(chunks), len(src))
	}
	shortReads := split(t, iotest.HalfReader(bytes.NewReader(src)))
	if len(shortReads) != len(chunks) {
		t.Fatalf("short reads produced %d chunks, want %d", len(shortReads), len(chunks))
	}

	var offset int
	for i, chunk := range chunks {
		size := len(chunk.Data)
		if size == 0 || size > MaxSize || (i < len(chunks)-1 && size < MinSize) {
			t.Fatalf("chunk %d has invalid size %d", i, size)
		}
		if chunk.Offset != int64(offset) || offset+size > len(src) || !bytes.Equal(chunk.Data, src[offset:offset+size]) {
			t.Fatalf("chunk %d does not match input at offset %d", i, offset)
		}
		if chunk.Hash != Sum(chunk.Data) || chunk.Hash != shortReads[i].Hash {
			t.Fatalf("chunk %d has wrong or unstable hash", i)
		}
		offset += size
	}
	if offset != len(src) {
		t.Fatalf("emitted %d bytes, want %d", offset, len(src))
	}

	prefix := bytes.Repeat([]byte{0x83}, 137)
	shifted := split(t, io.MultiReader(bytes.NewReader(prefix), bytes.NewReader(src)))
	original := make(map[Hash]bool)
	for _, chunk := range chunks {
		original[chunk.Hash] = true
	}
	var reused int
	for _, chunk := range shifted {
		if original[chunk.Hash] {
			reused++
		}
	}
	if reused < 2 {
		t.Fatalf("prefix insertion only preserved %d chunk hashes", reused)
	}
}

func TestSplitAtMaximumSize(t *testing.T) {
	chunks := split(t, bytes.NewReader(make([]byte, 2*MaxSize+3)))
	if len(chunks) != 3 {
		t.Fatalf("got %d chunks, want 3", len(chunks))
	}
	for i, want := range []int{MaxSize, MaxSize, 3} {
		if got := len(chunks[i].Data); got != want {
			t.Errorf("chunk %d has size %d, want %d", i, got, want)
		}
	}
}

func TestSplitErrors(t *testing.T) {
	readErr := errors.New("read failure")
	for _, want := range []error{readErr, io.ErrUnexpectedEOF} {
		reader := io.MultiReader(bytes.NewReader(make([]byte, MinSize+1)), iotest.ErrReader(want))
		err := Split(reader, func(Chunk) error {
			t.Error("emitted data after failed read")
			return nil
		})
		if !errors.Is(err, want) {
			t.Errorf("got read error %v, want %v", err, want)
		}
	}

	fullBuffer := io.MultiReader(bytes.NewReader(make([]byte, 2*MaxSize)), iotest.ErrReader(readErr))
	if err := Split(iotest.DataErrReader(fullBuffer), func(Chunk) error { return nil }); !errors.Is(err, readErr) {
		t.Errorf("got %v from a full read with an error, want %v", err, readErr)
	}

	stop := errors.New("stop splitting")
	var calls int
	err := Split(bytes.NewReader(make([]byte, MaxSize+1)), func(Chunk) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatalf("got %v after %d callbacks, want %v after one callback", err, calls, stop)
	}
}

func TestSumKnownVector(t *testing.T) {
	const want = "6437b3ac38465133ffb63b75273a8db548c558465d79db03fd359c6cd5bd9d85"
	if got := Sum([]byte("abc")).String(); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestConcurrentSplit(t *testing.T) {
	data := make([]byte, MaxSize+1)
	want := Sum(data[:MaxSize])
	for i := 0; i < 4; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			chunks := split(t, bytes.NewReader(data))
			if len(chunks) != 2 || chunks[0].Hash != want {
				t.Fatal("concurrent split produced different boundaries")
			}
		})
	}
}

func TestStoreDedupAndStats(t *testing.T) {
	base := t.TempDir()
	tmp := filepath.Join(base, "tmp")
	store, err := NewStore(base, tmp)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("abc")
	hash := put(t, store, data)
	if hash != Sum(data) {
		t.Fatalf("stored hash %s does not match data", hash)
	}
	name := hash.String()
	path := filepath.Join(base, name[:2], name[2:4], name)
	get(t, store, hash, data)

	stamp := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := put(t, store, data); got != hash {
		t.Fatalf("duplicate returned %s, want %s", got, hash)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("duplicate replaced the existing chunk")
	}

	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary directory has %d entries after Put", len(entries))
	}
	if err := os.WriteFile(filepath.Join(tmp, "chunk-leftover"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "extra"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	empty := put(t, store, nil)
	get(t, store, empty, nil)
	checkStats(t, store, Stats{Chunks: 2, Bytes: int64(len(data))})

	for i := 0; i < 2; i++ {
		if err := store.Delete(hash); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Get(hash); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v after delete, want not-exist error", err)
	}
	checkStats(t, store, Stats{Chunks: 1})
}

func TestStoreDetectsTampering(t *testing.T) {
	store := newTestStore(t)
	hash := put(t, store, []byte("plain"))
	if err := os.WriteFile(store.path(hash), []byte("alter"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := store.Get(hash); data != nil || !errors.Is(err, ErrCorrupt) {
		t.Fatalf("got %q, %v, want no data and ErrCorrupt", data, err)
	}
}

func TestStoreConcurrentPut(t *testing.T) {
	store := newTestStore(t)
	data := bytes.Repeat([]byte{0x61}, AvgSize)
	hash := Sum(data)
	var writers sync.WaitGroup
	for i := 0; i < 8; i++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			if got, err := store.Put(data); err != nil || got != hash {
				t.Errorf("Put returned %s, %v, want %s", got, err, hash)
			}
		}()
	}
	writers.Wait()
	get(t, store, hash, data)
	checkStats(t, store, Stats{Chunks: 1, Bytes: int64(len(data))})
}

func split(t *testing.T, reader io.Reader) []Chunk {
	t.Helper()
	var chunks []Chunk
	err := Split(reader, func(chunk Chunk) error {
		chunks = append(chunks, chunk)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return chunks
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	base := t.TempDir()
	store, err := NewStore(filepath.Join(base, "store"), filepath.Join(base, "tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func put(t *testing.T, store *Store, data []byte) Hash {
	t.Helper()
	hash, err := store.Put(data)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func get(t *testing.T, store *Store, hash Hash, want []byte) {
	t.Helper()
	got, err := store.Get(hash)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("stored data for %s does not match", hash)
	}
}

func checkStats(t *testing.T, store *Store, want Stats) {
	t.Helper()
	got, err := store.Stats()
	if err != nil || got != want {
		t.Fatalf("got stats %+v, %v, want %+v", got, err, want)
	}
}
