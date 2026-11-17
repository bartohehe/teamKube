package cluster

import (
	"context"
	"errors"
	"io"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/bartohehe/teamkube/internal/party"
)

// LogTailLines is how many past lines a pod log starts with.
const LogTailLines = 500

// Errors returned by PodLogs before the API server is asked.
var (
	ErrPodNotFound       = errors.New("pod not found")
	ErrContainerNotFound = errors.New("container not found")
)

// PodLogs opens the log of one container. With previous=false it follows
// the log until ctx is done or the container stops; with previous=true it
// returns the log of the last terminated run and ends.
//
// Each line starts with an RFC 3339 timestamp (Timestamps: true), which
// the server splits off. An empty container name means the main container.
func (c *Cluster) PodLogs(ctx context.Context, namespace, name, container string, previous bool) (io.ReadCloser, error) {
	// The cache answers "does this pod exist" without an API call, and
	// rejects names that are not pods at all.
	pod, err := c.pods.Pods(namespace).Get(name)
	if apierrors.IsNotFound(err) {
		return nil, ErrPodNotFound
	}
	if err != nil {
		return nil, err
	}

	if container == "" {
		main := party.MainContainer(pod.Annotations, &pod.Spec)
		if main == nil {
			return nil, ErrContainerNotFound
		}
		container = main.Name
	} else if !hasContainer(&pod.Spec, container) {
		return nil, ErrContainerNotFound
	}

	tail := int64(LogTailLines)
	opts := &corev1.PodLogOptions{
		Container:  container,
		Follow:     !previous,
		Previous:   previous,
		TailLines:  &tail,
		Timestamps: true,
	}
	return c.client.CoreV1().Pods(namespace).GetLogs(name, opts).Stream(ctx)
}

func hasContainer(spec *corev1.PodSpec, name string) bool {
	for _, c := range spec.Containers {
		if c.Name == name {
			return true
		}
	}
	return false
}
