package core

import (
	"sync"

	agentdropv1 "github.com/agentdrop/agentdrop/internal/gen/agentdrop/v1"
	"github.com/agentdrop/agentdrop/pkg/protocol"
)

// EventBus maintains an in-memory ring buffer of the last EventBufferSize
// events per workspace and fans out live events to Connect subscribers.
type EventBus struct {
	mu      sync.RWMutex
	cursor  int64
	ring    []*agentdropv1.DaemonEvent
	subs    map[uint64]chan *agentdropv1.DaemonEvent
	nextSub uint64
}

func NewEventBus() *EventBus {
	return &EventBus{
		ring: make([]*agentdropv1.DaemonEvent, 0, 256),
		subs: make(map[uint64]chan *agentdropv1.DaemonEvent),
	}
}

// Publish assigns a monotonic cursor (for non-transient events) or emits a
// transient event, then notifies all subscribers without blocking.
func (b *EventBus) Publish(ev *agentdropv1.DaemonEvent, transient bool) int64 {
	b.mu.Lock()
	var cur int64
	if !transient {
		b.cursor++
		cur = b.cursor
		ev.Cursor = cur
		if len(b.ring) >= protocol.EventBufferSize {
			copy(b.ring, b.ring[1:])
			b.ring[len(b.ring)-1] = ev
		} else {
			b.ring = append(b.ring, ev)
		}
	} else {
		cur = b.cursor
		ev.Cursor = cur
	}
	subs := make([]chan *agentdropv1.DaemonEvent, 0, len(b.subs))
	for _, ch := range b.subs {
		subs = append(subs, ch)
	}
	b.mu.Unlock()

	for _, ch := range subs {
		select {
		case ch <- ev:
		default:
			// Slow subscriber: drop oldest or skip; next reconnect resyncs if needed.
		}
	}
	return cur
}

func (b *EventBus) Cursor() int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.cursor
}

// Subscribe returns buffered events after fromCursor (or a resync event if
// fromCursor is older than the ring buffer) and a live channel + unsubscribe func.
func (b *EventBus) Subscribe(fromCursor int64) (backlog []*agentdropv1.DaemonEvent, resync bool, ch <-chan *agentdropv1.DaemonEvent, cancel func()) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if fromCursor > 0 && len(b.ring) > 0 {
		oldest := b.ring[0].Cursor
		if fromCursor < oldest-1 {
			resync = true
		} else {
			for _, ev := range b.ring {
				if ev.Cursor > fromCursor {
					backlog = append(backlog, ev)
				}
			}
		}
	} else if fromCursor == 0 {
		// Caller already loaded GetSnapshot at cursor; only stream future events.
	}

	b.nextSub++
	id := b.nextSub
	subCh := make(chan *agentdropv1.DaemonEvent, 256)
	b.subs[id] = subCh

	return backlog, resync, subCh, func() {
		b.mu.Lock()
		if c, ok := b.subs[id]; ok {
			delete(b.subs, id)
			close(c)
		}
		b.mu.Unlock()
	}
}
