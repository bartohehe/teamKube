package party

import "testing"

func TestInitials(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"MyMind", "MM"},
		{"LogiQ", "LQ"},
		{"GameLogg", "GL"},
		{"Portal kursów", "PK"},
		{"AdGuard Home", "AG"},
		{"mymind", "MY"},
		{"adguard-home", "AH"},
		{"logiq_api", "LA"},
		{"ćma", "ĆM"},
		{"x", "X"},
		{"", ""},
		{"k8s", "K8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Initials(tt.name); got != tt.want {
				t.Errorf("Initials(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestDisplayName(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		sources []map[string]string
		want    string
	}{
		{name: "key", key: "mymind", want: "mymind"},
		{name: "annotation", key: "courses", sources: []map[string]string{{AnnotationDisplayName: "Portal kursów"}}, want: "Portal kursów"},
		{name: "first source wins", key: "a", sources: []map[string]string{{AnnotationDisplayName: "One"}, {AnnotationDisplayName: "Two"}}, want: "One"},
		{name: "blank annotation ignored", key: "a", sources: []map[string]string{{AnnotationDisplayName: "  "}, {AnnotationDisplayName: "Two"}}, want: "Two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DisplayName(tt.key, tt.sources...); got != tt.want {
				t.Errorf("DisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColorIndex(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int // -1 means nil
	}{
		{name: "missing", value: "", want: -1},
		{name: "upper case with hash", value: "#FF7A6E", want: 1},
		{name: "lower case without hash", value: "9aa6ff", want: 7},
		{name: "first color", value: "#7CC4FF", want: 0},
		{name: "outside the palette", value: "#123456", want: -1},
		{name: "not a color", value: "red", want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ColorIndex(map[string]string{AnnotationColor: tt.value})
			switch {
			case tt.want == -1 && got != nil:
				t.Errorf("ColorIndex(%q) = %d, want nil", tt.value, *got)
			case tt.want >= 0 && (got == nil || *got != tt.want):
				t.Errorf("ColorIndex(%q) = %v, want %d", tt.value, got, tt.want)
			}
		})
	}
}
