package party

import (
	"reflect"
	"testing"
)

func TestWorkloadsOf(t *testing.T) {
	logiq := map[string]string{LabelPartOf: "logiq"}
	all := []Workload{
		workload(KindDeployment, "apps", "logiq-web", "1", logiq, "web:1"),
		workload(KindCronJob, "apps", "logiq-backup", "2", logiq, "backup:1"),
		workload(KindDeployment, "apps", "logiq-api", "3", logiq, "api:1"),
		workload(KindDeployment, "apps", "unlabeled", "4", nil, "other:1"),
		workload(KindDeployment, "mymind", "logiq-web", "5", logiq, "web:1"),
		workload(KindDeployment, "kube-system", "coredns", "6", nil, "coredns:1"),
	}

	names := func(ws []Workload) []string {
		var out []string
		for _, w := range ws {
			out = append(out, string(w.Kind)+"/"+w.Name)
		}
		return out
	}

	tests := []struct {
		name, ns, key string
		want          []string
	}{
		{
			name: "by label, sorted, other namespaces excluded", ns: "apps", key: "logiq",
			want: []string{"Deployment/logiq-api", "Deployment/logiq-web", "CronJob/logiq-backup"},
		},
		{name: "unlabeled workload belongs to the namespace group", ns: "apps", key: "apps", want: []string{"Deployment/unlabeled"}},
		{name: "unknown character", ns: "apps", key: "nope", want: nil},
		{name: "system namespace", ns: "kube-system", key: "kube-system", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(WorkloadsOf(all, tt.ns, tt.key)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WorkloadsOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWorkloadRef(t *testing.T) {
	if got := (WorkloadRef{Kind: KindStatefulSet, Name: "mymind-db"}).String(); got != "statefulset/mymind-db" {
		t.Errorf("String() = %q", got)
	}
	for kind, want := range map[WorkloadKind]bool{KindDeployment: true, KindStatefulSet: true, KindDaemonSet: true, KindCronJob: false} {
		if kind.Restartable() != want {
			t.Errorf("%s.Restartable() = %v", kind, !want)
		}
	}
}
