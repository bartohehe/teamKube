package party

import (
	"slices"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

// SecretRefs returns the names of Secrets a pod spec refers to through
// envFrom, env secretKeyRef and volumes (including projected volumes).
// It reads only names from the spec, never the Secrets themselves.
func SecretRefs(spec *corev1.PodSpec) []string {
	set := map[string]bool{}
	containers := slices.Concat(spec.InitContainers, spec.Containers)
	for i := range containers {
		c := &containers[i]
		for _, from := range c.EnvFrom {
			if from.SecretRef != nil {
				set[from.SecretRef.Name] = true
			}
		}
		for _, env := range c.Env {
			if env.ValueFrom != nil && env.ValueFrom.SecretKeyRef != nil {
				set[env.ValueFrom.SecretKeyRef.Name] = true
			}
		}
	}
	for _, v := range spec.Volumes {
		if v.Secret != nil {
			set[v.Secret.SecretName] = true
		}
		if v.Projected != nil {
			for _, src := range v.Projected.Sources {
				if src.Secret != nil {
					set[src.Secret.Name] = true
				}
			}
		}
	}
	delete(set, "")
	return sortedKeys(set)
}

// ClaimRefs returns the PersistentVolumeClaim names mounted by a pod spec.
func ClaimRefs(spec *corev1.PodSpec) []string {
	set := map[string]bool{}
	for _, v := range spec.Volumes {
		if v.PersistentVolumeClaim != nil {
			set[v.PersistentVolumeClaim.ClaimName] = true
		}
	}
	delete(set, "")
	return sortedKeys(set)
}

// IsStatefulClaim reports whether a PVC name was created from a StatefulSet
// volumeClaimTemplate: "<template>-<statefulset>-<ordinal>".
func IsStatefulClaim(claim, template, statefulSet string) bool {
	rest, ok := strings.CutPrefix(claim, template+"-"+statefulSet+"-")
	if !ok || rest == "" {
		return false
	}
	_, err := strconv.Atoi(rest)
	return err == nil
}

// ClaimBytes is the bound capacity of a claim, or its request while it is
// not bound yet.
func ClaimBytes(pvc *corev1.PersistentVolumeClaim) int64 {
	if q, ok := pvc.Status.Capacity[corev1.ResourceStorage]; ok {
		return q.Value()
	}
	if q, ok := pvc.Spec.Resources.Requests[corev1.ResourceStorage]; ok {
		return q.Value()
	}
	return 0
}

// PodContainers lists the regular containers of a pod, marking those whose
// previous run failed.
func PodContainers(pod *corev1.Pod) []Container {
	crashed := map[string]bool{}
	for _, cs := range pod.Status.ContainerStatuses {
		if t := cs.LastTerminationState.Terminated; t != nil && t.ExitCode != 0 {
			crashed[cs.Name] = true
		}
		if w := cs.State.Waiting; w != nil && w.Reason == "CrashLoopBackOff" {
			crashed[cs.Name] = true
		}
	}
	out := make([]Container, 0, len(pod.Spec.Containers))
	for _, c := range pod.Spec.Containers {
		out = append(out, Container{Name: c.Name, Crashed: crashed[c.Name]})
	}
	return out
}

// equipment fills images, volumes and the secret count of a character from
// its workload templates and its pods.
func equipment(app *App, g *group, claims []*corev1.PersistentVolumeClaim) {
	specs := make([]*corev1.PodSpec, 0, len(g.workloads)+len(g.pods))
	for i := range g.workloads {
		specs = append(specs, &g.workloads[i].Template.Spec)
	}
	for _, p := range g.pods {
		specs = append(specs, &p.Spec)
	}

	images, secrets, claimNames := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, s := range specs {
		for _, c := range s.Containers {
			if c.Image != "" {
				images[c.Image] = true
			}
		}
		for _, name := range SecretRefs(s) {
			secrets[name] = true
		}
		for _, name := range ClaimRefs(s) {
			claimNames[name] = true
		}
	}

	byName := map[string]*corev1.PersistentVolumeClaim{}
	for _, pvc := range claims {
		if pvc.Namespace == g.namespace {
			byName[pvc.Name] = pvc
		}
	}
	// StatefulSet claims exist even while the set is scaled to zero.
	for _, w := range g.workloads {
		for _, tpl := range w.ClaimTemplates {
			for name := range byName {
				if IsStatefulClaim(name, tpl, w.Name) {
					claimNames[name] = true
				}
			}
		}
	}

	app.Images = sortedKeys(images)
	app.Secrets = len(secrets)
	app.Volumes = []Volume{}
	for _, name := range sortedKeys(claimNames) {
		v := Volume{Name: name}
		if pvc := byName[name]; pvc != nil {
			v.Bytes = ClaimBytes(pvc)
		}
		app.Volumes = append(app.Volumes, v)
	}
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
