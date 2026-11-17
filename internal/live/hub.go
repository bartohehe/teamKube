// Package live keeps the current snapshot and fans it out to Server-Sent
// Events subscribers.
package live

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"time"
)

// Hub holds the latest snapshot as encoded JSON and the set of subscribers.
//
// Snapshots are passed around as []byte: they are encoded once and the
// same bytes go to /api/snapshot and to every stream, and comparing bytes
// is an easy way to skip updates that change nothing.
type Hub struct {
	mu      sync.Mutex
	current []byte
	subs    map[chan []byte]struct{}
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{subs: map[chan []byte]struct{}{}}
}

// Current returns the latest snapshot, or nil before the first one.
// Callers must not modify the returned slice.
func (h *Hub) Current() []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.current
}

// Publish stores a snapshot and sends it to every subscriber. It reports
// whether anything changed.
func (h *Hub) Publish(snapshot []byte) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if bytes.Equal(h.current, snapshot) {
		return false
	}
	h.current = snapshot
	for ch := range h.subs {
		replace(ch, snapshot)
	}
	return true
}

// Subscribe returns a channel that receives every new snapshot, starting
// with the current one, and a function that ends the subscription.
func (h *Hub) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 1)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	if h.current != nil {
		ch <- h.current
	}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

// replace puts v into a one-slot channel, dropping an unread older value.
// Every snapshot is complete, so a slow client only ever needs the newest
// one and never blocks the hub.
func replace(ch chan []byte, v []byte) {
	select {
	case <-ch:
	default:
	}
	ch <- v
}

// Run rebuilds the snapshot after changes and on a fixed interval until ctx
// is done.
//
// Changes are debounced: a burst of informer events (a rollout touches many
// objects) leads to one rebuild after `debounce`. The interval rebuild
// catches state that changes with time alone, such as a pod that has been
// starting for longer than the trouble threshold.
//
// build returns nil (and no error) while there is nothing to publish yet,
// for example before the informer caches have synced.
func Run(ctx context.Context, log *slog.Logger, h *Hub, changes <-chan struct{}, build func() ([]byte, error), debounce, interval time.Duration) {
	rebuild := func() {
		b, err := build()
		if err != nil {
			log.Error("build snapshot", "err", err)
			return
		}
		if b != nil {
			h.Publish(b)
		}
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// A nil channel blocks forever in select, which disables that case
	// until a change arms the timer.
	var debounced <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-changes:
			if debounced == nil {
				debounced = time.After(debounce)
			}
		case <-debounced:
			debounced = nil
			rebuild()
		case <-ticker.C:
			rebuild()
		}
	}
}
