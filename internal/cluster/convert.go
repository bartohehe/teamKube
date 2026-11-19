package cluster

import (
	"log/slog"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/bartohehe/teamkube/internal/party"
)

// workloads flattens the four controller kinds into party.Workload.
func workloads(deps []*appsv1.Deployment, sts []*appsv1.StatefulSet, ds []*appsv1.DaemonSet, cjs []*batchv1.CronJob) []party.Workload {
	out := make([]party.Workload, 0, len(deps)+len(sts)+len(ds)+len(cjs))
	add := func(kind party.WorkloadKind, m *metav1.ObjectMeta, tpl *corev1.PodTemplateSpec) {
		out = append(out, party.Workload{
			Kind: kind, Namespace: m.Namespace, Name: m.Name, UID: m.UID,
			Labels: m.Labels, Annotations: m.Annotations, Template: *tpl,
		})
	}
	for _, d := range deps {
		add(party.KindDeployment, &d.ObjectMeta, &d.Spec.Template)
	}
	for _, s := range sts {
		add(party.KindStatefulSet, &s.ObjectMeta, &s.Spec.Template)
		for _, tpl := range s.Spec.VolumeClaimTemplates {
			last := &out[len(out)-1]
			last.ClaimTemplates = append(last.ClaimTemplates, tpl.Name)
		}
	}
	for _, d := range ds {
		add(party.KindDaemonSet, &d.ObjectMeta, &d.Spec.Template)
	}
	for _, c := range cjs {
		add(party.KindCronJob, &c.ObjectMeta, &c.Spec.JobTemplate.Spec.Template)
	}
	return out
}

// revisions turns ReplicaSets and ControllerRevisions into rollout records
// of the controller that owns them.
func revisions(rss []*appsv1.ReplicaSet, crs []*appsv1.ControllerRevision) []party.Revision {
	out := make([]party.Revision, 0, len(rss)+len(crs))
	add := func(m *metav1.ObjectMeta, image string) {
		if owner := metav1.GetControllerOfNoCopy(m); owner != nil {
			out = append(out, party.Revision{OwnerUID: owner.UID, CreatedAt: m.CreationTimestamp.Time, Name: m.Name, Image: image})
		}
	}
	for _, rs := range rss {
		image := ""
		if c := party.MainContainer(rs.Spec.Template.Annotations, &rs.Spec.Template.Spec); c != nil {
			image = c.Image
		}
		add(&rs.ObjectMeta, image)
	}
	// ControllerRevision data is an opaque patch; the image is not read.
	for _, cr := range crs {
		add(&cr.ObjectMeta, "")
	}
	return out
}

// ingressRoutes reduces Ingresses to hosts and backend Services.
func ingressRoutes(ings []*networkingv1.Ingress) []party.Route {
	out := make([]party.Route, 0, len(ings))
	for _, ing := range ings {
		r := party.Route{Namespace: ing.Namespace, Labels: ing.Labels}

		// A TLS entry without hosts covers every host of the Ingress.
		tls := map[string]string{} // host -> TLS secret name
		tlsAll := false
		for _, t := range ing.Spec.TLS {
			if len(t.Hosts) == 0 {
				tlsAll = true
			}
			for _, h := range t.Hosts {
				tls[h] = t.SecretName
			}
		}

		if b := ing.Spec.DefaultBackend; b != nil && b.Service != nil {
			r.Services = append(r.Services, b.Service.Name)
		}
		for _, rule := range ing.Spec.Rules {
			if rule.Host != "" {
				secret, ok := tls[rule.Host]
				r.Hosts = append(r.Hosts, party.RouteHost{Host: rule.Host, Secure: tlsAll || ok, SecretName: secret})
			}
			if rule.HTTP == nil {
				continue
			}
			for _, p := range rule.HTTP.Paths {
				if p.Backend.Service != nil {
					r.Services = append(r.Services, p.Backend.Service.Name)
				}
			}
		}
		out = append(out, r)
	}
	return out
}

// The few Gateway API fields the panel reads. Decoding unstructured objects
// into these small structs avoids a dependency on the Gateway API module.
type httpRouteSpec struct {
	Hostnames  []string `json:"hostnames"`
	ParentRefs []struct {
		Group       *string `json:"group"`
		Kind        *string `json:"kind"`
		Namespace   *string `json:"namespace"`
		Name        string  `json:"name"`
		SectionName *string `json:"sectionName"`
	} `json:"parentRefs"`
	Rules []struct {
		BackendRefs []struct {
			Group     *string `json:"group"`
			Kind      *string `json:"kind"`
			Namespace *string `json:"namespace"`
			Name      string  `json:"name"`
		} `json:"backendRefs"`
	} `json:"rules"`
}

type gatewaySpec struct {
	Listeners []struct {
		Name     string `json:"name"`
		Protocol string `json:"protocol"`
	} `json:"listeners"`
}

// httpRoutes reduces HTTPRoutes to hosts and backend Services. A host is
// secure when a parent Gateway listener (the named section, if any) speaks
// HTTPS.
func httpRoutes(routes, gateways []runtime.Object, log *slog.Logger) []party.Route {
	type gwKey struct{ ns, name string }
	https := map[gwKey]map[string]bool{} // gateway -> listener name -> HTTPS
	for _, obj := range gateways {
		u, ok := obj.(*unstructured.Unstructured)
		if !ok {
			continue
		}
		var spec gatewaySpec
		if err := decodeSpec(u, &spec); err != nil {
			log.Warn("cannot read Gateway", "namespace", u.GetNamespace(), "name", u.GetName(), "err", err)
			continue
		}
		listeners := map[string]bool{}
		for _, l := range spec.Listeners {
			listeners[l.Name] = l.Protocol == "HTTPS"
		}
		https[gwKey{u.GetNamespace(), u.GetName()}] = listeners
	}

	out := make([]party.Route, 0, len(routes))
	for _, obj := range routes {
		u, ok := obj.(*unstructured.Unstructured)
		if !ok {
			continue
		}
		var spec httpRouteSpec
		if err := decodeSpec(u, &spec); err != nil {
			log.Warn("cannot read HTTPRoute", "namespace", u.GetNamespace(), "name", u.GetName(), "err", err)
			continue
		}

		secure := false
		for _, p := range spec.ParentRefs {
			if !isDefault(p.Group, "gateway.networking.k8s.io") || !isDefault(p.Kind, "Gateway") {
				continue
			}
			ns := u.GetNamespace()
			if p.Namespace != nil {
				ns = *p.Namespace
			}
			for name, isHTTPS := range https[gwKey{ns, p.Name}] {
				if isHTTPS && (p.SectionName == nil || *p.SectionName == name) {
					secure = true
				}
			}
		}

		r := party.Route{Namespace: u.GetNamespace(), Labels: u.GetLabels()}
		for _, h := range spec.Hostnames {
			r.Hosts = append(r.Hosts, party.RouteHost{Host: h, Secure: secure})
		}
		for _, rule := range spec.Rules {
			for _, b := range rule.BackendRefs {
				sameNS := b.Namespace == nil || *b.Namespace == u.GetNamespace()
				if sameNS && isDefault(b.Group, "") && isDefault(b.Kind, "Service") {
					r.Services = append(r.Services, b.Name)
				}
			}
		}
		out = append(out, r)
	}
	return out
}

// isDefault reports whether an optional field is unset or equals the API
// default value def.
func isDefault(v *string, def string) bool { return v == nil || *v == def }

// decodeSpec converts the "spec" field of an unstructured object into out.
func decodeSpec(u *unstructured.Unstructured, out any) error {
	return decodeField(u, "spec", out)
}
