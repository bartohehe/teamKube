package party

// Well-known labels used to group objects into characters.
const (
	LabelPartOf   = "app.kubernetes.io/part-of"
	LabelInstance = "app.kubernetes.io/instance"
)

// systemNamespaces hold cluster plumbing, shown in the camp as Zaplecze
// rather than as characters.
var systemNamespaces = map[string]bool{
	"kube-system":     true,
	"kube-public":     true,
	"kube-node-lease": true,
}

// IsSystemNamespace reports whether ns belongs to Zaplecze.
func IsSystemNamespace(ns string) bool {
	return systemNamespaces[ns]
}

// GroupKey returns the key of the character an object belongs to.
//
// The rule is: app.kubernetes.io/part-of, then app.kubernetes.io/instance,
// and finally the namespace. Several label sets may be given (for a
// workload: its own labels, then its pod template labels). Label priority
// wins over set order, so part-of on the template beats instance on the
// object.
func GroupKey(namespace string, labelSets ...map[string]string) string {
	for _, label := range []string{LabelPartOf, LabelInstance} {
		for _, set := range labelSets {
			// Reading from a nil map is fine in Go and returns "".
			if v := set[label]; v != "" {
				return v
			}
		}
	}
	return namespace
}

// AppID builds the cluster-wide unique ID of a character.
func AppID(namespace, key string) string {
	return namespace + "/" + key
}
