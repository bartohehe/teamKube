package party

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// podBuilder keeps test pods short to write.
type podBuilder struct{ corev1.Pod }

func newPod(phase corev1.PodPhase) *podBuilder {
	b := &podBuilder{}
	b.Name = "p"
	b.Namespace = "ns"
	b.Status.Phase = phase
	return b
}

func (b *podBuilder) ready(status corev1.ConditionStatus, reason string) *podBuilder {
	b.Status.Conditions = append(b.Status.Conditions, corev1.PodCondition{Type: corev1.PodReady, Status: status, Reason: reason})
	return b
}

func (b *podBuilder) waiting(reason string) *podBuilder {
	b.Status.ContainerStatuses = append(b.Status.ContainerStatuses, corev1.ContainerStatus{
		Name: "c", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason}},
	})
	return b
}

func (b *podBuilder) build() *corev1.Pod { return &b.Pod }

func TestPodEffect(t *testing.T) {
	crashAfterOOM := newPod(corev1.PodRunning).ready(corev1.ConditionFalse, "ContainersNotReady").waiting("CrashLoopBackOff").build()
	crashAfterOOM.Status.ContainerStatuses[0].LastTerminationState.Terminated = &corev1.ContainerStateTerminated{Reason: "OOMKilled", ExitCode: 137}

	terminatedError := newPod(corev1.PodRunning).build()
	terminatedError.Status.ContainerStatuses = []corev1.ContainerStatus{{
		Name: "c", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}},
	}}

	sidecarDone := newPod(corev1.PodRunning).ready(corev1.ConditionTrue, "").build()
	sidecarDone.Status.ContainerStatuses = []corev1.ContainerStatus{{
		Name: "init-done", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Completed", ExitCode: 0}},
	}}

	unschedulable := newPod(corev1.PodPending).build()
	unschedulable.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: "Unschedulable"}}

	evicted := newPod(corev1.PodFailed).build()
	evicted.Status.Reason = "Evicted"

	initFailing := newPod(corev1.PodPending).build()
	initFailing.Status.InitContainerStatuses = []corev1.ContainerStatus{{
		Name: "migrate", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
	}}
	initFailing.Status.ContainerStatuses = []corev1.ContainerStatus{{
		Name: "app", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "PodInitializing"}},
	}}

	// Pending first, failure second: the failure must win.
	mixed := newPod(corev1.PodRunning).waiting("ContainerCreating").waiting("ImagePullBackOff").build()

	tests := []struct {
		name string
		pod  *corev1.Pod
		want *Effect
	}{
		{name: "healthy", pod: newPod(corev1.PodRunning).ready(corev1.ConditionTrue, "").build(), want: nil},
		{name: "completed", pod: newPod(corev1.PodSucceeded).build(), want: &Effect{EffectResting, SeverityStopped, "Completed"}},
		{name: "crash loop", pod: newPod(corev1.PodRunning).waiting("CrashLoopBackOff").build(), want: &Effect{EffectUnconscious, SeverityFailed, "CrashLoopBackOff"}},
		{name: "crash loop after OOM", pod: crashAfterOOM, want: &Effect{EffectExhausted, SeverityFailed, "OOMKilled"}},
		{name: "terminated with error", pod: terminatedError, want: &Effect{EffectUnconscious, SeverityFailed, "Error"}},
		{name: "image pull back-off", pod: newPod(corev1.PodPending).waiting("ImagePullBackOff").build(), want: &Effect{EffectNoEquipment, SeverityFailed, "ImagePullBackOff"}},
		{name: "image pull error", pod: newPod(corev1.PodPending).waiting("ErrImagePull").build(), want: &Effect{EffectNoEquipment, SeverityFailed, "ErrImagePull"}},
		{name: "config error", pod: newPod(corev1.PodPending).waiting("CreateContainerConfigError").build(), want: &Effect{EffectBadlyEquipped, SeverityFailed, "CreateContainerConfigError"}},
		{name: "creating", pod: newPod(corev1.PodPending).waiting("ContainerCreating").build(), want: &Effect{EffectRising, SeverityPending, "ContainerCreating"}},
		{name: "pending without statuses", pod: newPod(corev1.PodPending).build(), want: &Effect{EffectRising, SeverityPending, "Pending"}},
		{name: "unschedulable", pod: unschedulable, want: &Effect{EffectNoRoom, SeverityPending, "Unschedulable"}},
		{name: "running, not ready", pod: newPod(corev1.PodRunning).ready(corev1.ConditionFalse, "ContainersNotReady").build(), want: &Effect{EffectRising, SeverityPending, "ContainersNotReady"}},
		{name: "unknown waiting reason", pod: newPod(corev1.PodPending).waiting("SomethingNew").build(), want: &Effect{EffectRising, SeverityPending, "SomethingNew"}},
		{name: "evicted", pod: evicted, want: &Effect{EffectUnconscious, SeverityFailed, "Evicted"}},
		{name: "finished sidecar is fine", pod: sidecarDone, want: nil},
		{name: "failing init container", pod: initFailing, want: &Effect{EffectUnconscious, SeverityFailed, "CrashLoopBackOff"}},
		{name: "failure beats pending", pod: mixed, want: &Effect{EffectNoEquipment, SeverityFailed, "ImagePullBackOff"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PodEffect(tt.pod)
			switch {
			case got == nil && tt.want == nil:
			case got == nil || tt.want == nil:
				t.Fatalf("PodEffect() = %+v, want %+v", got, tt.want)
			case *got != *tt.want:
				t.Errorf("PodEffect() = %+v, want %+v", *got, *tt.want)
			}
		})
	}
}

func TestIsTrouble(t *testing.T) {
	now := time.Date(2026, 11, 17, 22, 0, 0, 0, time.UTC)
	limit := 3 * time.Minute

	tests := []struct {
		name   string
		effect *Effect
		since  time.Time
		want   bool
	}{
		{name: "healthy", effect: nil, since: now, want: false},
		{name: "failure right away", effect: &Effect{Severity: SeverityFailed}, since: now, want: true},
		{name: "rising for a minute", effect: &Effect{Severity: SeverityPending}, since: now.Add(-time.Minute), want: false},
		{name: "rising exactly at the limit", effect: &Effect{Severity: SeverityPending}, since: now.Add(-limit), want: false},
		{name: "rising too long", effect: &Effect{Severity: SeverityPending}, since: now.Add(-4 * time.Minute), want: true},
		{name: "resting", effect: &Effect{Severity: SeverityStopped}, since: now.Add(-time.Hour), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTrouble(tt.effect, tt.since, now, limit); got != tt.want {
				t.Errorf("IsTrouble() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPodSince(t *testing.T) {
	created := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	changed := time.Date(2026, 11, 17, 21, 48, 0, 0, time.UTC)

	fresh := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{CreationTimestamp: metav1.NewTime(created)}}
	withReady := fresh.DeepCopy()
	withReady.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, LastTransitionTime: metav1.NewTime(changed)}}

	if got := PodSince(fresh); !got.Equal(created) {
		t.Errorf("PodSince(no condition) = %v, want %v", got, created)
	}
	if got := PodSince(withReady); !got.Equal(changed) {
		t.Errorf("PodSince(ready condition) = %v, want %v", got, changed)
	}
}

func TestCountsForHP(t *testing.T) {
	tests := map[corev1.PodPhase]bool{
		corev1.PodPending:   true,
		corev1.PodRunning:   true,
		corev1.PodUnknown:   true,
		corev1.PodSucceeded: false,
		corev1.PodFailed:    false,
	}
	for phase, want := range tests {
		if got := CountsForHP(newPod(phase).build()); got != want {
			t.Errorf("CountsForHP(%s) = %v, want %v", phase, got, want)
		}
	}
}
