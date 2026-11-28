// Package chunk splits file content and stores chunks by their BLAKE3 hashes.
package chunk

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"sync"

	fastcdc "github.com/jotfs/fastcdc-go"
	"github.com/zeebo/blake3"
)

const (
	MinSize = 256 * 1024
	AvgSize = 1024 * 1024
	MaxSize = 4 * 1024 * 1024
)

// FastCDC v0.2.0 writes its shared gear table in NewChunker, even with seed zero.
// Next reads that table when it computes a boundary.
var gearTableMu sync.RWMutex

// Hash is a 256-bit BLAKE3 content hash.
type Hash [32]byte

// Sum returns the BLAKE3 hash of data.
func Sum(data []byte) Hash {
	return blake3.Sum256(data)
}

// String returns the lowercase hexadecimal form of the hash.
func (h Hash) String() string {
	return hex.EncodeToString(h[:])
}

// Chunk holds the content, digest, and starting byte offset of a file segment.
type Chunk struct {
	Hash   Hash
	Offset int64
	Data   []byte
}

// Split emits chunks in file order. The callback owns each chunk's data.
// An empty reader yields one empty chunk. The final chunk may be smaller than MinSize.
func Split(r io.Reader, emit func(Chunk) error) error {
	reader := bufio.NewReaderSize(r, MinSize+1)
	prefix, err := reader.Peek(MinSize + 1)
	if err == io.EOF {
		data := bytes.Clone(prefix)
		return emit(Chunk{Hash: Sum(data), Data: data})
	}
	if err != nil {
		return fmt.Errorf("read chunk at byte 0: %w", err)
	}

	gearTableMu.Lock()
	cdc, err := fastcdc.NewChunker(&gearTableReader{reader: reader}, fastcdc.Options{
		MinSize:     MinSize,
		AverageSize: AvgSize,
		MaxSize:     MaxSize,
	})
	gearTableMu.Unlock()
	if err != nil {
		return fmt.Errorf("initialize FastCDC: %w", err)
	}

	var offset int64
	for {
		next, err := nextChunk(cdc)
		switch err {
		case nil:
			data := bytes.Clone(next.Data)
			if err := emit(Chunk{Hash: Sum(data), Offset: offset, Data: data}); err != nil {
				return err
			}
			offset += int64(len(data))
		case io.EOF:
			return nil
		default:
			return fmt.Errorf("read chunk at byte %d: %w", offset, err)
		}
	}
}

func nextChunk(cdc *fastcdc.Chunker) (fastcdc.Chunk, error) {
	gearTableMu.RLock()
	defer gearTableMu.RUnlock()
	return cdc.Next()
}

type gearTableReader struct {
	reader io.Reader
	err    error
}

func (r *gearTableReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	// FastCDC fills its buffer before it reads the table. Release the lock
	// while waiting for a reader, so other chunkers can still be created.
	gearTableMu.RUnlock()
	defer gearTableMu.RLock()
	n, err := r.reader.Read(p)
	if err == io.ErrUnexpectedEOF {
		// FastCDC treats a bare ErrUnexpectedEOF as a normal end of input.
		err = fmt.Errorf("input reader: %w", err)
	}
	if err != nil && err != io.EOF {
		// ReadFull can discard an error returned with a full buffer.
		r.err = err
	}
	return n, err
}
