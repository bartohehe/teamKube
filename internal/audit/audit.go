// Package audit records every action taken from the panel.
//
// Entries go to the structured log (so they survive in the pod log and any
// log collector) and to a small in-memory ring that the Dziennik screen
// shows. The ring is lost on restart, by design: the panel keeps no state.
package audit

import (
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Capacity is how many entries the in-memory log keeps.
const Capacity = 200

// Action names.
const (
	ActionRevive  = "revive"  // Wskrześ: delete a pod
	ActionRestart = "restart" // Odnów siły: rollout restart
	ActionDismiss = "dismiss" // Odpraw z drużyny: delete workloads
	ActionRenew   = "renew"   // Odnów ochronę: re-issue a certificate
)

// Entry is one audited action.
type Entry struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	// App is the character ID ("<namespace>/<key>"); Target the object
	// acted on directly (a pod name, or empty for whole-app actions).
	Namespace string `json:"namespace"`
	App       string `json:"app"`
	Target    string `json:"target"`
	// Actor identifies who asked; the remote address until login exists.
	Actor string `json:"actor"`
	OK    bool   `json:"ok"`
	// Error is the error code when OK is false.
	Error string `json:"error,omitempty"`
	// Changed lists objects actually changed, e.g. "deployment/logiq-api".
	Changed []string `json:"changed"`
}

// Log is a concurrency-safe ring of recent entries.
type Log struct {
	log *slog.Logger
	// changes signals new entries (buffer of one, like cluster changes),
	// so the Dziennik updates right after an action.
	changes chan struct{}

	mu      sync.Mutex
	entries []Entry // oldest first, at most Capacity
}

// New returns an empty audit log writing to logger.
func New(logger *slog.Logger) *Log {
	return &Log{log: logger, changes: make(chan struct{}, 1)}
}

// Record stores an entry and writes it to the structured log.
func (l *Log) Record(e Entry) {
	if e.Changed == nil {
		e.Changed = []string{}
	}
	l.log.Info("audit",
		"action", e.Action, "app", e.App, "target", e.Target, "actor", e.Actor,
		"ok", e.OK, "error", e.Error, "changed", e.Changed)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, e)
	if over := len(l.entries) - Capacity; over > 0 {
		// Copy into a new slice so the dropped entries can be garbage
		// collected instead of staying alive in the old backing array.
		l.entries = slices.Clone(l.entries[over:])
	}
	select {
	case l.changes <- struct{}{}:
	default:
	}
}

// Entries returns a copy of the stored entries, newest first.
func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := slices.Clone(l.entries)
	slices.Reverse(out)
	return out
}

// Changes delivers a signal after new entries are recorded.
func (l *Log) Changes() <-chan struct{} { return l.changes }
