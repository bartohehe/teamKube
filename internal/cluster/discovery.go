package cluster

import (
	"fmt"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/discovery"

	"github.com/bartohehe/teamkube/internal/party"
)

// Optional APIs the panel uses when they exist.
const (
	gatewayGroupVersion     = "gateway.networking.k8s.io/v1"
	certManagerGroupVersion = "cert-manager.io/v1"
	metricsGroupVersion     = "metrics.k8s.io/v1beta1"
)

// Discover asks the API server which optional APIs are installed.
//
// Talos does not ship metrics-server, and Gateway API and cert-manager are
// add-ons, so every one of them may be missing. Discovery runs once at
// start-up: installing one of them later needs a panel restart.
func Discover(d discovery.DiscoveryInterface) (party.Capabilities, error) {
	var caps party.Capabilities
	var err error

	if caps.GatewayAPI, err = hasResources(d, gatewayGroupVersion, "httproutes", "gateways"); err != nil {
		return caps, err
	}
	if caps.CertManager, err = hasResources(d, certManagerGroupVersion, "certificates"); err != nil {
		return caps, err
	}
	if caps.Metrics, err = hasResources(d, metricsGroupVersion, "pods", "nodes"); err != nil {
		return caps, err
	}
	return caps, nil
}

// hasResources reports whether every named resource exists in groupVersion.
// A missing group version is a normal "no", not an error.
func hasResources(d discovery.DiscoveryInterface, groupVersion string, names ...string) (bool, error) {
	list, err := d.ServerResourcesForGroupVersion(groupVersion)
	// A registered but broken aggregated API (metrics-server down) answers
	// 503; for the panel that is the same as not having it.
	if apierrors.IsNotFound(err) || apierrors.IsServiceUnavailable(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("discover %s: %w", groupVersion, err)
	}
	for _, name := range names {
		if !slices.ContainsFunc(list.APIResources, func(r metav1.APIResource) bool { return r.Name == name }) {
			return false, nil
		}
	}
	return true, nil
}
