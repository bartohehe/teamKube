package party

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/bartohehe/teamkube/internal/audit"
)

// Event is an events.k8s.io/v1 Event reduced to what the log needs.
type Event struct {
	At     time.Time
	Type   string // "Normal" or "Warning"
	Reason string
	Note   string
	// Count is how often the event repeated (series), at least 1.
	Count int32
	// Regarding is the object the event is about.
	Kind      string
	Namespace string
	Name      string
}

// LogKind names what happened. The frontend turns it into a sentence.
type LogKind string

// Log entry kinds.
const (
	LogPromoted     LogKind = "promoted"     // new version rolled out: awans
	LogRenewed      LogKind = "renewed"      // same version rolled out again
	LogCrashed      LogKind = "crashed"      // container crashed and restarts
	LogNoEquipment  LogKind = "noEquipment"  // image cannot be pulled
	LogRising       LogKind = "rising"       // image being pulled
	LogNoRoom       LogKind = "noRoom"       // pod cannot be scheduled
	LogUnhealthy    LogKind = "unhealthy"    // probe failed
	LogNodeReady    LogKind = "nodeReady"    // node became Ready
	LogNodeNotReady LogKind = "nodeNotReady" // node stopped answering
	LogNodeJoined   LogKind = "nodeJoined"   // node registered
	LogNodeRebooted LogKind = "nodeRebooted" // node restarted
	LogCertIssued   LogKind = "certIssued"   // certificate issued
	LogWarning      LogKind = "warning"      // any other warning
	LogAction       LogKind = "action"       // done from the panel (audit)
)

// LogEntry is one line of the Dziennik.
type LogEntry struct {
	At       time.Time `json:"at"`
	Kind     LogKind   `json:"kind"`
	Severity Severity  `json:"severity"`
	// Character the entry belongs to, if any (portrait and name).
	AppID      string `json:"appId"`
	AppName    string `json:"appName"`
	Initials   string `json:"initials"`
	ColorIndex *int   `json:"colorIndex"`
	// Node for node entries.
	Node string `json:"node"`
	// Object is "kind/name", e.g. "pod/logiq-api-7f9c6d-x2kq8".
	Object string `json:"object"`
	// Reason and Note are the raw Kubernetes reason and message.
	Reason string `json:"reason"`
	Note   string `json:"note"`
	Count  int32  `json:"count"`
	// Level is the version for promoted and renewed entries.
	Level string `json:"level"`
	// Action, Error and Changed describe panel actions.
	Action  string   `json:"action"`
	Error   string   `json:"error"`
	Changed []string `json:"changed"`
}

// LogLimit is how many entries the log keeps.
const LogLimit = 150

// RevisionWindow is how far back rollouts appear in the log.
const RevisionWindow = 7 * 24 * time.Hour

// TranslateEvent turns a Kubernetes event into a log entry. Events that
// only describe normal work (Scheduled, Pulled, Created, Started, Killing)
// return false: the log shows what needs attention and what changed.
func TranslateEvent(e Event) (LogEntry, bool) {
	entry := LogEntry{
		At:     e.At,
		Object: strings.ToLower(e.Kind) + "/" + e.Name,
		Reason: e.Reason,
		Note:   e.Note,
		Count:  max(e.Count, 1),
	}
	warning := e.Type == "Warning"
	note := strings.ToLower(e.Note)

	switch e.Kind {
	case "Pod":
		switch {
		case e.Reason == "BackOff" && strings.Contains(note, "image"):
			entry.Kind, entry.Severity = LogNoEquipment, SeverityFailed
		case e.Reason == "BackOff":
			entry.Kind, entry.Severity = LogCrashed, SeverityFailed
		case e.Reason == "Failed" && strings.Contains(note, "image"):
			entry.Kind, entry.Severity = LogNoEquipment, SeverityFailed
		case e.Reason == "Pulling":
			entry.Kind, entry.Severity = LogRising, SeverityPending
		case e.Reason == "FailedScheduling":
			entry.Kind, entry.Severity = LogNoRoom, SeverityPending
		case e.Reason == "Unhealthy":
			entry.Kind, entry.Severity = LogUnhealthy, SeverityPending
		case warning:
			entry.Kind, entry.Severity = LogWarning, SeverityFailed
		default:
			return LogEntry{}, false
		}
	case "Node":
		entry.Node = e.Name
		switch {
		case e.Reason == "NodeReady":
			entry.Kind, entry.Severity = LogNodeReady, SeverityOK
		case e.Reason == "NodeNotReady":
			entry.Kind, entry.Severity = LogNodeNotReady, SeverityFailed
		case e.Reason == "RegisteredNode":
			entry.Kind, entry.Severity = LogNodeJoined, SeverityOK
		case e.Reason == "Rebooted":
			entry.Kind, entry.Severity = LogNodeRebooted, SeverityPending
		case warning:
			entry.Kind, entry.Severity = LogWarning, SeverityFailed
		default:
			return LogEntry{}, false
		}
	case "Certificate":
		switch {
		case e.Reason == "Issuing" && strings.Contains(note, "successfully issued"):
			entry.Kind, entry.Severity = LogCertIssued, SeverityOK
		case warning:
			entry.Kind, entry.Severity = LogWarning, SeverityFailed
		default:
			return LogEntry{}, false
		}
	default:
		if !warning {
			return LogEntry{}, false
		}
		entry.Kind, entry.Severity = LogWarning, SeverityFailed
	}
	return entry, true
}

// revisionEntries turns recent rollouts into log entries: a new image is a
// promotion (awans), the same image again is a renewal (Odnów siły or any
// other rollout restart). The first revision of a workload is its first
// deployment, also shown as a promotion.
func revisionEntries(revs []Revision, owners map[string]Workload, appOf map[string]string, now time.Time) []LogEntry {
	byOwner := map[string][]Revision{}
	for _, r := range revs {
		byOwner[string(r.OwnerUID)] = append(byOwner[string(r.OwnerUID)], r)
	}

	var out []LogEntry
	for uid, list := range byOwner {
		w, ok := owners[uid]
		if !ok {
			continue
		}
		slices.SortFunc(list, func(a, b Revision) int { return a.CreatedAt.Compare(b.CreatedAt) })
		for i, r := range list {
			if now.Sub(r.CreatedAt) > RevisionWindow {
				continue
			}
			kind := LogPromoted
			level := ""
			if r.Image != "" {
				level = ImageLevel(r.Image)
				if i > 0 && list[i-1].Image == r.Image {
					kind = LogRenewed
				}
			}
			out = append(out, LogEntry{
				At: r.CreatedAt, Kind: kind, Severity: SeverityOK, Level: level,
				AppID:  appOf[uid],
				Object: WorkloadRef{Kind: w.Kind, Name: w.Name}.String(),
			})
		}
	}
	return out
}

// auditEntries turns panel actions into log entries. nsApp names the
// character of a namespace, for actions that only know their namespace
// (Odnów ochronę acts on a certificate, not on a character).
func auditEntries(entries []audit.Entry, nsApp func(namespace string) string) []LogEntry {
	out := make([]LogEntry, 0, len(entries))
	for _, e := range entries {
		sev := SeverityOK
		if !e.OK {
			sev = SeverityFailed
		}
		le := LogEntry{
			At: e.At, Kind: LogAction, Severity: sev, AppID: e.App, Action: e.Action,
			Error: e.Error, Changed: e.Changed,
		}
		if le.AppID == "" && nsApp != nil {
			le.AppID = nsApp(e.Namespace)
		}
		if e.Target != "" {
			le.Object = e.Target
			if e.Action == audit.ActionRevive {
				le.Object = "pod/" + e.Target
			}
		}
		out = append(out, le)
	}
	return out
}

// sortLog orders entries newest first and keeps the newest LogLimit.
func sortLog(entries []LogEntry) []LogEntry {
	slices.SortStableFunc(entries, func(a, b LogEntry) int {
		return cmp.Or(b.At.Compare(a.At), strings.Compare(a.Object, b.Object))
	})
	if entries == nil {
		entries = []LogEntry{}
	}
	if len(entries) > LogLimit {
		entries = entries[:LogLimit]
	}
	for i := range entries {
		if entries[i].Changed == nil {
			entries[i].Changed = []string{}
		}
	}
	return entries
}
