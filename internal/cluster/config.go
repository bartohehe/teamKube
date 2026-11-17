// Package cluster connects to the Kubernetes API and keeps the state the
// panel needs in informer caches.
package cluster

import (
	"errors"
	"fmt"
	"os"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// userAgent identifies the panel in API server audit logs.
const userAgent = "teamkube"

// RESTConfig returns the API client configuration and a short description
// of where it came from.
//
// Inside a pod it uses the ServiceAccount token (in-cluster config).
// Elsewhere it follows kubectl's rules: the KUBECONFIG variable (a list of
// files separated by ';' on Windows and ':' elsewhere), or ~/.kube/config,
// and the current context.
func RESTConfig() (*rest.Config, string, error) {
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		cfg, err := rest.InClusterConfig()
		if err != nil {
			return nil, "", fmt.Errorf("in-cluster config: %w", err)
		}
		cfg.UserAgent = userAgent
		return cfg, "in-cluster", nil
	}

	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	loader := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, &clientcmd.ConfigOverrides{})
	cfg, err := loader.ClientConfig()
	if err != nil {
		if clientcmd.IsEmptyConfig(err) || errors.Is(err, clientcmd.ErrEmptyConfig) {
			return nil, "", errors.New("no kubeconfig found: set KUBECONFIG or create ~/.kube/config (talosctl kubeconfig)")
		}
		return nil, "", fmt.Errorf("kubeconfig: %w", err)
	}
	cfg.UserAgent = userAgent

	source := "kubeconfig"
	if raw, err := loader.RawConfig(); err == nil && raw.CurrentContext != "" {
		source = "kubeconfig, context " + raw.CurrentContext
	}
	return cfg, source, nil
}
