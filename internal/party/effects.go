package party

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

// waitingEffects maps the reason of a waiting container to an effect.
// The table follows DESIGN.md; the extra image and container-creation
// reasons are close relatives of the ones listed there.
var waitingEffects = map[string]Effect{
	"CrashLoopBackOff":           {Kind: EffectUnconscious, Severity: SeverityFailed},
	"ImagePullBackOff":           {Kind: EffectNoEquipment, Severity: SeverityFailed},
	"ErrImagePull":               {Kind: EffectNoEquipment, Severity: SeverityFailed},
	"InvalidImageName":           {Kind: EffectNoEquipment, Severity: SeverityFailed},
	"ErrImageNeverPull":          {Kind: EffectNoEquipment, Severity: SeverityFailed},
	"CreateContainerConfigError": {Kind: EffectBadlyEquipped, Severity: SeverityFailed},
	"CreateContainerError":       {Kind: EffectBadlyEquipped, Severity: SeverityFailed},
	"ContainerCreating":          {Kind: EffectRising, Severity: SeverityPending},
	"PodInitializing":            {Kind: EffectRising, Severity: SeverityPending},
}

const reasonOOMKilled = "OOMKilled"

// PodEffect returns the status effect of a pod, or nil for a healthy one.
//
// When several containers have problems, a failure wins over a pending
// state, so "Nieprzytomny" is never hidden behind "Wstaje".
func PodEffect(pod *corev1.Pod) *Effect {
	switch pod.Status.Phase {
	case corev1.PodSucceeded:
		return &Effect{Kind: EffectResting, Severity: SeverityStopped, Reason: "Completed"}
	case corev1.PodFailed:
		if e := containerEffect(pod); e != nil && e.Severity == SeverityFailed {
			return e
		}
		reason := pod.Status.Reason // e.g. Evicted
		if reason == "" {
			reason = "Error"
		}
		return &Effect{Kind: EffectUnconscious, Severity: SeverityFailed, Reason: reason}
	}

	if e := containerEffect(pod); e != nil {
		return e
	}

	if pod.Status.Phase == corev1.PodPending {
		if c := podCondition(pod, corev1.PodScheduled); c != nil &&
			c.Status == corev1.ConditionFalse && c.Reason == corev1.PodReasonUnschedulable {
			return &Effect{Kind: EffectNoRoom, Severity: SeverityPending, Reason: corev1.PodReasonUnschedulable}
		}
		return &Effect{Kind: EffectRising, Severity: SeverityPending, Reason: string(corev1.PodPending)}
	}

	// Running (or Unknown) but not ready: probes are still failing.
	if !PodReady(pod) {
		reason := "NotReady"
		if c := podCondition(pod, corev1.PodReady); c != nil && c.Reason != "" {
			reason = c.Reason
		}
		return &Effect{Kind: EffectRising, Severity: SeverityPending, Reason: reason}
	}
	return nil
}

// containerEffect looks at init and regular containers and returns the
// worst effect found, or nil.
func containerEffect(pod *corev1.Pod) *Effect {
	var pending *Effect
	statuses := append(append([]corev1.ContainerStatus{}, pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)

	for i := range statuses {
		e := statusEffect(&statuses[i])
		if e == nil {
			continue
		}
		if e.Severity == SeverityFailed {
			return e
		}
		if pending == nil {
			pending = e
		}
	}
	return pending
}

// statusEffect maps one container status to an effect.
func statusEffect(cs *corev1.ContainerStatus) *Effect {
	if w := cs.State.Waiting; w != nil && w.Reason != "" {
		// A container restarting after being OOM-killed waits in
		// CrashLoopBackOff; "Wyczerpany: OOMKilled" says more.
		if w.Reason == "CrashLoopBackOff" {
			if last := cs.LastTerminationState.Terminated; last != nil && last.Reason == reasonOOMKilled {
				return &Effect{Kind: EffectExhausted, Severity: SeverityFailed, Reason: reasonOOMKilled}
			}
		}
		e, ok := waitingEffects[w.Reason]
		if !ok {
			// An unknown waiting reason: treat as still starting. It turns
			// into trouble once it lasts longer than the threshold.
			e = Effect{Kind: EffectRising, Severity: SeverityPending}
		}
		e.Reason = w.Reason
		return &e
	}

	if t := cs.State.Terminated; t != nil && t.ExitCode != 0 {
		if t.Reason == reasonOOMKilled {
			return &Effect{Kind: EffectExhausted, Severity: SeverityFailed, Reason: reasonOOMKilled}
		}
		reason := t.Reason
		if reason == "" {
			reason = "Error"
		}
		return &Effect{Kind: EffectUnconscious, Severity: SeverityFailed, Reason: reason}
	}
	return nil
}

// PodReady reports whether a pod is running and its Ready condition is true.
func PodReady(pod *corev1.Pod) bool {
	if pod.Status.Phase != corev1.PodRunning {
		return false
	}
	c := podCondition(pod, corev1.PodReady)
	return c != nil && c.Status == corev1.ConditionTrue
}

// CountsForHP reports whether a pod belongs in the HP total. Finished pods
// (Succeeded, e.g. from a CronJob, or Failed, e.g. Evicted) do not: they
// are not supposed to run any more.
func CountsForHP(pod *corev1.Pod) bool {
	return pod.Status.Phase != corev1.PodSucceeded && pod.Status.Phase != corev1.PodFailed
}

// PodSince returns when the pod entered its current state: the last
// transition of the Ready condition, or the creation time when the pod has
// no such condition yet.
func PodSince(pod *corev1.Pod) time.Time {
	if c := podCondition(pod, corev1.PodReady); c != nil && !c.LastTransitionTime.IsZero() {
		return c.LastTransitionTime.Time
	}
	return pod.CreationTimestamp.Time
}

// IsTrouble reports whether an effect needs attention: every failure, and
// a pending state that has lasted longer than troubleAfter.
func IsTrouble(e *Effect, since, now time.Time, troubleAfter time.Duration) bool {
	if e == nil {
		return false
	}
	switch e.Severity {
	case SeverityFailed:
		return true
	case SeverityPending:
		return now.Sub(since) > troubleAfter
	default:
		return false
	}
}

func podCondition(pod *corev1.Pod, t corev1.PodConditionType) *corev1.PodCondition {
	for i := range pod.Status.Conditions {
		if pod.Status.Conditions[i].Type == t {
			return &pod.Status.Conditions[i]
		}
	}
	return nil
}
