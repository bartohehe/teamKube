package party

import (
	"cmp"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
)

// group collects everything that belongs to one character while Build
// walks the input.
type group struct {
	namespace string
	key       string
	pods      []*corev1.Pod
	workloads []Workload
	hosts     map[string]bool // host -> secure
}

// Build computes the snapshot from the cluster state.
func Build(in Input) Snapshot {
	nsAnnotations := make(map[string]map[string]string, len(in.Namespaces))
	for _, ns := range in.Namespaces {
		nsAnnotations[ns.Name] = ns.Annotations
	}

	groups := map[string]*group{}
	groupFor := func(namespace, key string) *group {
		id := AppID(namespace, key)
		g, ok := groups[id]
		if !ok {
			g = &group{namespace: namespace, key: key, hosts: map[string]bool{}}
			groups[id] = g
		}
		return g
	}

	snap := Snapshot{
		Capabilities: in.Capabilities,
		Apps:         []App{},
		System:       []Pod{},
	}

	for _, pod := range in.Pods {
		if pod.Status.Phase != corev1.PodSucceeded {
			snap.Journey.Pods++
		}
		if IsSystemNamespace(pod.Namespace) {
			p := podView(pod, in.Now, in.TroubleAfter)
			snap.System = append(snap.System, p)
			if p.Trouble {
				snap.Journey.Trouble++
			}
			continue
		}
		g := groupFor(pod.Namespace, GroupKey(pod.Namespace, pod.Labels))
		g.pods = append(g.pods, pod)
	}

	for _, w := range in.Workloads {
		if IsSystemNamespace(w.Namespace) {
			continue
		}
		g := groupFor(w.Namespace, GroupKey(w.Namespace, w.Labels, w.Template.Labels))
		g.workloads = append(g.workloads, w)
	}

	hosts := attachRoutes(in, groups)

	for _, g := range groups {
		// A route alone (no pods, no workloads) is not a character.
		if len(g.pods) == 0 && len(g.workloads) == 0 {
			continue
		}
		app := buildApp(g, in, nsAnnotations[g.namespace])
		snap.Journey.Trouble += app.Trouble
		snap.Apps = append(snap.Apps, app)
	}

	slices.SortFunc(snap.Apps, func(a, b App) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			strings.Compare(a.ID, b.ID),
		)
	})
	slices.SortFunc(snap.System, func(a, b Pod) int {
		return cmp.Or(strings.Compare(a.Namespace, b.Namespace), strings.Compare(a.Name, b.Name))
	})

	snap.Journey.Apps = len(snap.Apps)
	snap.Journey.Nodes = len(in.Nodes)
	snap.Journey.Since = oldestReadyNode(in.Nodes)

	apps := make(map[string]*App, len(snap.Apps))
	for i := range snap.Apps {
		apps[snap.Apps[i].ID] = &snap.Apps[i]
	}
	snap.Nodes = NodeViews(in.Nodes, in.Pods, in.NodeUsage, in.NodeDisk)
	snap.Places = buildPlaces(hosts, apps, in.Certificates, in.Capabilities.CertManager, in.Now)
	snap.Log = buildLog(in, groups, apps)
	return snap
}

// buildLog assembles the Dziennik from events, rollouts and the audit log,
// and puts the character's portrait on every entry that has one.
func buildLog(in Input, groups map[string]*group, apps map[string]*App) []LogEntry {
	// Which character owns a pod or a workload, for event attribution.
	owner := map[string]string{} // "kind/namespace/name" -> app ID
	byUID := map[string]Workload{}
	appOfUID := map[string]string{}
	for id, g := range groups {
		for _, p := range g.pods {
			owner["pod/"+p.Namespace+"/"+p.Name] = id
		}
		for _, w := range g.workloads {
			owner[strings.ToLower(string(w.Kind))+"/"+w.Namespace+"/"+w.Name] = id
			byUID[string(w.UID)] = w
			appOfUID[string(w.UID)] = id
		}
	}

	var entries []LogEntry
	for _, e := range in.Events {
		le, ok := TranslateEvent(e)
		if !ok || IsSystemNamespace(e.Namespace) && le.Node == "" && le.Severity != SeverityFailed {
			continue
		}
		le.AppID = owner[strings.ToLower(e.Kind)+"/"+e.Namespace+"/"+e.Name]
		if le.AppID == "" && e.Namespace != "" && groups[AppID(e.Namespace, e.Namespace)] != nil {
			// A pod that is already gone: fall back to the namespace character.
			le.AppID = AppID(e.Namespace, e.Namespace)
		}
		entries = append(entries, le)
	}

	entries = append(entries, revisionEntries(in.Revisions, byUID, appOfUID, in.Now)...)
	nsApp := func(ns string) string {
		if groups[AppID(ns, ns)] != nil {
			return AppID(ns, ns)
		}
		return ""
	}
	entries = append(entries, auditEntries(in.Audit, nsApp)...)

	for i := range entries {
		e := &entries[i]
		if e.AppID == "" {
			continue
		}
		if app := apps[e.AppID]; app != nil {
			e.AppName, e.Initials, e.ColorIndex = app.Name, app.Initials, app.ColorIndex
		} else {
			// The character is gone (dismissed): use its key.
			_, key, _ := strings.Cut(e.AppID, "/")
			e.AppName, e.Initials = key, Initials(key)
		}
	}
	return sortLog(entries)
}

func buildApp(g *group, in Input, nsAnnotations map[string]string) App {
	main := MainWorkload(g.workloads, g.key)

	// Annotation sources: the main workload first, then the others, and the
	// namespace only when the namespace itself is the character.
	var sources []map[string]string
	if main != nil {
		sources = append(sources, main.Annotations)
	}
	for i := range g.workloads {
		if main == nil || g.workloads[i].UID != main.UID {
			sources = append(sources, g.workloads[i].Annotations)
		}
	}
	if g.key == g.namespace {
		sources = append(sources, nsAnnotations)
	}

	name := DisplayName(g.key, sources...)
	app := App{
		ID:         AppID(g.namespace, g.key),
		Namespace:  g.namespace,
		Key:        g.key,
		Name:       name,
		Initials:   Initials(name),
		ColorIndex: ColorIndex(sources...),
		Level:      appLevel(main, g.pods),
		Effects:    []Effect{},
		Addresses:  []Address{},
		Pods:       make([]Pod, 0, len(g.pods)),
	}

	owners := make(map[types.UID]bool, len(g.workloads))
	for _, w := range g.workloads {
		owners[w.UID] = true
	}
	app.PromotedAt = LastPromotion(owners, in.Revisions)

	slices.SortFunc(g.pods, func(a, b *corev1.Pod) int { return strings.Compare(a.Name, b.Name) })
	var resting []Effect
	for _, pod := range g.pods {
		p := podView(pod, in.Now, in.TroubleAfter)
		app.Pods = append(app.Pods, p)
		if p.Trouble {
			app.Trouble++
		}
		if CountsForHP(pod) {
			app.HP.Total++
			if p.Ready {
				app.HP.Ready++
			}
		}
		if p.Effect == nil {
			continue
		}
		if p.Effect.Kind == EffectResting {
			resting = append(resting, *p.Effect)
			continue
		}
		app.Effects = append(app.Effects, *p.Effect)
	}
	// Completed pods are normal next to running ones (a CronJob of a web
	// app). "Odpoczywa" is shown only when nothing in the squad runs.
	if app.HP.Total == 0 {
		app.Effects = append(app.Effects, resting...)
	}
	app.Effects = distinctEffects(app.Effects)

	app.CPU = ResourceStat(g.pods, in.Usage, corev1.ResourceCPU)
	app.Memory = ResourceStat(g.pods, in.Usage, corev1.ResourceMemory)
	equipment(&app, g, in.Claims)
	app.Workloads = workloadRefs(g.workloads)

	for host, secure := range g.hosts {
		scheme := "http://"
		if secure {
			scheme = "https://"
		}
		app.Addresses = append(app.Addresses, Address{Host: host, URL: scheme + host})
	}
	slices.SortFunc(app.Addresses, func(a, b Address) int { return strings.Compare(a.Host, b.Host) })

	return app
}

// appLevel takes the image of the main container of the main workload, or
// of the first pod when the character has no workloads (bare pods).
func appLevel(main *Workload, pods []*corev1.Pod) string {
	if main != nil {
		if c := MainContainer(main.Template.Annotations, &main.Template.Spec); c != nil {
			return ImageLevel(c.Image)
		}
	}
	for _, pod := range pods {
		if c := MainContainer(pod.Annotations, &pod.Spec); c != nil {
			return ImageLevel(c.Image)
		}
	}
	return ""
}

// severityRank orders effects worst first.
var severityRank = map[Severity]int{SeverityFailed: 0, SeverityPending: 1, SeverityStopped: 2}

// distinctEffects drops duplicates (three replicas in the same crash loop
// show one chip) and sorts failures first, keeping the original order
// otherwise.
func distinctEffects(effects []Effect) []Effect {
	seen := map[Effect]bool{}
	out := effects[:0]
	for _, e := range effects {
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b Effect) int { return severityRank[a.Severity] - severityRank[b.Severity] })
	return out
}

func podView(pod *corev1.Pod, now time.Time, troubleAfter time.Duration) Pod {
	effect := PodEffect(pod)
	since := PodSince(pod)
	var restarts int32
	for _, cs := range pod.Status.ContainerStatuses {
		restarts += cs.RestartCount
	}
	return Pod{
		Name:       pod.Name,
		Namespace:  pod.Namespace,
		Node:       pod.Spec.NodeName,
		Ready:      PodReady(pod),
		Restarts:   restarts,
		CreatedAt:  pod.CreationTimestamp.Time,
		Effect:     effect,
		Since:      since,
		Trouble:    IsTrouble(effect, since, now, troubleAfter),
		Containers: PodContainers(pod),
		Owned:      metav1.GetControllerOfNoCopy(&pod.ObjectMeta) != nil,
	}
}

// attachRoutes adds route hosts to characters. A route belongs to the
// characters whose pods its backend Services select; when that finds
// nothing (no Service, no selector), the route's own labels decide.
func attachRoutes(in Input, groups map[string]*group) []placeHost {
	var places []placeHost
	services := map[string]*corev1.Service{}
	for _, s := range in.Services {
		services[s.Namespace+"/"+s.Name] = s
	}
	podsByNS := map[string][]*corev1.Pod{}
	for _, p := range in.Pods {
		podsByNS[p.Namespace] = append(podsByNS[p.Namespace], p)
	}

	for _, r := range in.Routes {
		if IsSystemNamespace(r.Namespace) {
			continue
		}
		ids := map[string]bool{}
		for _, name := range r.Services {
			svc := services[r.Namespace+"/"+name]
			if svc == nil || len(svc.Spec.Selector) == 0 {
				continue
			}
			sel := labels.SelectorFromSet(svc.Spec.Selector)
			for _, p := range podsByNS[r.Namespace] {
				if sel.Matches(labels.Set(p.Labels)) {
					ids[AppID(p.Namespace, GroupKey(p.Namespace, p.Labels))] = true
				}
			}
		}
		if len(ids) == 0 {
			ids[AppID(r.Namespace, GroupKey(r.Namespace, r.Labels))] = true
		}

		// The map shows every host once, with the first character (by ID) it
		// belongs to; a host without a character is still a place.
		owner := ""
		for _, id := range sortedKeys(ids) {
			if groups[id] != nil {
				owner = id
				break
			}
		}
		for _, h := range r.Hosts {
			if h.Host == "" || strings.HasPrefix(h.Host, "*") {
				continue
			}
			places = append(places, placeHost{host: h.Host, namespace: r.Namespace, secure: h.Secure, secretName: h.SecretName, appID: owner})
			for id := range ids {
				if g := groups[id]; g != nil {
					g.hosts[h.Host] = g.hosts[h.Host] || h.Secure
				}
			}
		}
	}
	return places
}

// oldestReadyNode returns when the longest-running Ready node became Ready.
func oldestReadyNode(nodes []*corev1.Node) *time.Time {
	var oldest *time.Time
	for _, n := range nodes {
		for _, c := range n.Status.Conditions {
			if c.Type != corev1.NodeReady || c.Status != corev1.ConditionTrue {
				continue
			}
			t := c.LastTransitionTime.Time
			if oldest == nil || t.Before(*oldest) {
				oldest = &t
			}
		}
	}
	return oldest
}
