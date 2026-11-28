package oplog

import (
	"testing"
	"time"
)

func TestHLCMonotonicAndObserve(t *testing.T) {
	h := NewHLC()
	t1 := h.Now()
	t2 := h.Now()
	if t2 <= t1 {
		t.Fatalf("expected t2 (%d) > t1 (%d)", t2, t1)
	}

	futureMs := uint64(time.Now().Add(10 * time.Second).UnixMilli())
	remote := Pack(futureMs, 7)
	t3 := h.Observe(remote)
	if t3 <= remote {
		t.Fatalf("expected observed t3 (%d) > remote (%d)", t3, remote)
	}
}

func TestIsFutureSkewed(t *testing.T) {
	now := time.Now()
	okTs := Pack(uint64(now.Add(2*time.Minute).UnixMilli()), 0)
	if IsFutureSkewed(okTs, now) {
		t.Fatal("expected 2m ahead not to be skewed")
	}
	badTs := Pack(uint64(now.Add(6*time.Minute).UnixMilli()), 0)
	if !IsFutureSkewed(badTs, now) {
		t.Fatal("expected 6m ahead to be skewed")
	}
}

func TestCompareLWW(t *testing.T) {
	if CompareLWW(200, "dev_a", 100, "dev_z") <= 0 {
		t.Fatal("higher HLC should win")
	}
	if CompareLWW(100, "dev_b", 100, "dev_a") <= 0 {
		t.Fatal("higher device ID should tie-break")
	}
}
