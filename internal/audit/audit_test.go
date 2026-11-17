package audit

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLogKeepsNewestFirstAndCaps(t *testing.T) {
	var buf bytes.Buffer
	l := New(slog.New(slog.NewTextHandler(&buf, nil)))
	start := time.Date(2026, 11, 17, 21, 0, 0, 0, time.UTC)

	for i := range Capacity + 5 {
		l.Record(Entry{At: start.Add(time.Duration(i) * time.Second), Action: ActionRevive, Target: fmt.Sprintf("pod-%d", i), OK: true})
	}

	got := l.Entries()
	if len(got) != Capacity {
		t.Fatalf("len = %d, want %d", len(got), Capacity)
	}
	if got[0].Target != fmt.Sprintf("pod-%d", Capacity+4) {
		t.Errorf("newest = %s", got[0].Target)
	}
	if got[len(got)-1].Target != "pod-5" {
		t.Errorf("oldest kept = %s, want pod-5", got[len(got)-1].Target)
	}
	if got[0].Changed == nil {
		t.Error("Changed is nil; JSON would say null instead of []")
	}

	// Entries returns a copy: changing it must not touch the log.
	got[0].Target = "changed"
	if l.Entries()[0].Target == "changed" {
		t.Error("Entries shares memory with the log")
	}

	if !strings.Contains(buf.String(), "msg=audit") || !strings.Contains(buf.String(), "action=revive") {
		t.Errorf("structured log missing audit lines: %q", buf.String()[:200])
	}
}
