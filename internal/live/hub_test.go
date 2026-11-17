package live

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestHubPublishAndSubscribe(t *testing.T) {
	h := NewHub()
	if h.Current() != nil {
		t.Fatal("new hub has a snapshot")
	}

	early, cancelEarly := h.Subscribe()
	defer cancelEarly()

	if !h.Publish([]byte(`{"v":1}`)) {
		t.Fatal("first publish reported no change")
	}
	if h.Publish([]byte(`{"v":1}`)) {
		t.Error("identical publish reported a change")
	}
	if got := string(<-early); got != `{"v":1}` {
		t.Errorf("early subscriber got %s", got)
	}

	// A late subscriber gets the current snapshot right away.
	late, cancelLate := h.Subscribe()
	if got := string(<-late); got != `{"v":1}` {
		t.Errorf("late subscriber got %s", got)
	}

	// A slow subscriber sees only the newest of several snapshots.
	h.Publish([]byte(`{"v":2}`))
	h.Publish([]byte(`{"v":3}`))
	if got := string(<-late); got != `{"v":3}` {
		t.Errorf("slow subscriber got %s, want the newest", got)
	}

	cancelLate()
	h.Publish([]byte(`{"v":4}`))
	select {
	case v := <-late:
		t.Errorf("unsubscribed channel received %s", v)
	default:
	}
}

// synctest runs the test in a bubble with a fake clock: time.Sleep and
// timers advance instantly once every goroutine in the bubble is blocked.
func TestRunDebouncesChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		h := NewHub()
		changes := make(chan struct{}, 1)
		var builds atomic.Int32
		build := func() ([]byte, error) {
			n := builds.Add(1)
			return []byte{byte(n)}, nil
		}
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		go Run(ctx, log, h, changes, build, 200*time.Millisecond, time.Hour)

		// Three changes within the debounce window: one rebuild.
		for range 3 {
			changes <- struct{}{}
			time.Sleep(50 * time.Millisecond)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if n := builds.Load(); n != 1 {
			t.Errorf("builds after a burst = %d, want 1", n)
		}

		// The interval rebuild runs without any change.
		time.Sleep(time.Hour)
		synctest.Wait()
		if n := builds.Load(); n != 2 {
			t.Errorf("builds after the interval = %d, want 2", n)
		}
	})
}

func TestRunSkipsNil(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		h := NewHub()
		changes := make(chan struct{}, 1)
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		go Run(ctx, log, h, changes, func() ([]byte, error) { return nil, nil }, time.Millisecond, time.Hour)

		changes <- struct{}{}
		time.Sleep(time.Second)
		synctest.Wait()
		if h.Current() != nil {
			t.Error("nil build was published")
		}
	})
}
