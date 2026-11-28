package oplog

import (
	"fmt"
	"sync"
	"time"
)

// HLC is a 64-bit Hybrid Logical Clock:
// high 48 bits = physical milliseconds since Unix epoch
// low 16 bits  = logical counter for same-millisecond ordering.
type HLC struct {
	mu   sync.Mutex
	last uint64
}

func NewHLC() *HLC {
	return &HLC{}
}

// Pack constructs a 64-bit HLC from physical ms and logical counter.
func Pack(ms uint64, counter uint16) uint64 {
	return (ms << 16) | uint64(counter)
}

// Unpack splits a 64-bit HLC into physical ms and logical counter.
func Unpack(ts uint64) (ms uint64, counter uint16) {
	return ts >> 16, uint16(ts & 0xFFFF)
}

// Now advances the local HLC for a newly generated local event.
func (h *HLC) Now() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	nowMs := uint64(time.Now().UnixMilli())
	lastMs, lastCnt := Unpack(h.last)

	if nowMs > lastMs {
		h.last = Pack(nowMs, 0)
	} else {
		h.last = Pack(lastMs, lastCnt+1)
	}
	return h.last
}

// Observe updates the local HLC upon receiving a remote timestamp.
// Per Backend-Plan §8.2, ops more than 5 minutes ahead of local wall clock
// are rejected/held by callers using IsFutureSkewed.
func (h *HLC) Observe(remote uint64) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	nowMs := uint64(time.Now().UnixMilli())
	lastMs, lastCnt := Unpack(h.last)
	remMs, remCnt := Unpack(remote)

	maxMs := nowMs
	if lastMs > maxMs {
		maxMs = lastMs
	}
	if remMs > maxMs {
		maxMs = remMs
	}

	var nextCnt uint16
	switch {
	case maxMs == lastMs && maxMs == remMs:
		if lastCnt > remCnt {
			nextCnt = lastCnt + 1
		} else {
			nextCnt = remCnt + 1
		}
	case maxMs == lastMs:
		nextCnt = lastCnt + 1
	case maxMs == remMs:
		nextCnt = remCnt + 1
	default:
		nextCnt = 0
	}

	h.last = Pack(maxMs, nextCnt)
	return h.last
}

// IsFutureSkewed returns true if ts is more than 5 minutes ahead of local wall clock.
func IsFutureSkewed(ts uint64, now time.Time) bool {
	tsMs, _ := Unpack(ts)
	maxAllowed := uint64(now.Add(5 * time.Minute).UnixMilli())
	return tsMs > maxAllowed
}

// CompareLWW orders two (hlc, originDevice) pairs deterministically.
// Returns >0 if (hlcA, devA) wins over (hlcB, devB), <0 if it loses, 0 if identical.
func CompareLWW(hlcA uint64, devA string, hlcB uint64, devB string) int {
	if hlcA > hlcB {
		return 1
	}
	if hlcA < hlcB {
		return -1
	}
	if devA > devB {
		return 1
	}
	if devA < devB {
		return -1
	}
	return 0
}

// VersionVector tracks the highest seen origin_seq per origin_device.
type VersionVector map[string]uint64

func (vv VersionVector) Merge(other VersionVector) {
	for dev, seq := range other {
		if seq > vv[dev] {
			vv[dev] = seq
		}
	}
}

func (vv VersionVector) String() string {
	return fmt.Sprintf("%v", map[string]uint64(vv))
}
