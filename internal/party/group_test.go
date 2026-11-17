package party

import "testing"

func TestGroupKey(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		sets      []map[string]string
		want      string
	}{
		{name: "no labels uses namespace", namespace: "mymind", want: "mymind"},
		{name: "nil set", namespace: "mymind", sets: []map[string]string{nil}, want: "mymind"},
		{name: "instance", namespace: "apps", sets: []map[string]string{{LabelInstance: "logiq"}}, want: "logiq"},
		{
			name:      "part-of beats instance",
			namespace: "apps",
			sets:      []map[string]string{{LabelInstance: "logiq-api", LabelPartOf: "logiq"}},
			want:      "logiq",
		},
		{
			name:      "part-of on template beats instance on object",
			namespace: "apps",
			sets:      []map[string]string{{LabelInstance: "logiq-api"}, {LabelPartOf: "logiq"}},
			want:      "logiq",
		},
		{
			name:      "object instance when template has nothing",
			namespace: "apps",
			sets:      []map[string]string{{LabelInstance: "gamelogg"}, {"app": "web"}},
			want:      "gamelogg",
		},
		{name: "empty label value is ignored", namespace: "adguard", sets: []map[string]string{{LabelPartOf: ""}}, want: "adguard"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GroupKey(tt.namespace, tt.sets...); got != tt.want {
				t.Errorf("GroupKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsSystemNamespace(t *testing.T) {
	tests := map[string]bool{
		"kube-system":     true,
		"kube-public":     true,
		"kube-node-lease": true,
		"default":         false,
		"mymind":          false,
		"kube-flannel":    false,
	}
	for ns, want := range tests {
		if got := IsSystemNamespace(ns); got != want {
			t.Errorf("IsSystemNamespace(%q) = %v, want %v", ns, got, want)
		}
	}
}
