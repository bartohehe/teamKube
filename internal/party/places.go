package party

import (
	"slices"
	"strings"
	"time"
)

// Certificate is a cert-manager Certificate reduced to what the map shows.
type Certificate struct {
	Namespace  string
	Name       string
	SecretName string
	DNSNames   []string
	NotAfter   *time.Time
	// Ready is the status of the Ready condition: "True", "False" or ""
	// when cert-manager has not reported yet.
	Ready       string
	ReadyReason string
}

// Certificate states shown as Ochrona.
const (
	CertValid    = "valid"    // Ochrona do 14 stycznia
	CertExpiring = "expiring" // Ochrona wygasa za 6 dni
	CertExpired  = "expired"  // Ochrona wygasła
	CertFailing  = "failing"  // cert-manager reports a problem
	CertPending  = "pending"  // not issued yet
)

// ExpiringWithin is when a valid certificate starts to count as expiring.
// cert-manager renews at two thirds of the lifetime (30 days before the
// end for a 90-day certificate), so a certificate this close to its end
// means renewal is not working.
const ExpiringWithin = 14 * 24 * time.Hour

// CertState decides how protection is shown.
func CertState(c Certificate, now time.Time) string {
	switch {
	case c.NotAfter != nil && !now.Before(*c.NotAfter):
		return CertExpired
	case c.Ready == "False" && c.NotAfter == nil:
		// Never issued and cert-manager says why.
		if c.ReadyReason == "" || c.ReadyReason == "DoesNotExist" || c.ReadyReason == "InProgress" {
			return CertPending
		}
		return CertFailing
	case c.NotAfter == nil:
		return CertPending
	case c.Ready == "False":
		return CertFailing
	case c.NotAfter.Sub(now) <= ExpiringWithin:
		return CertExpiring
	default:
		return CertValid
	}
}

// CertView is the protection of one place.
type CertView struct {
	Namespace string     `json:"namespace"`
	Name      string     `json:"name"`
	NotAfter  *time.Time `json:"notAfter"`
	State     string     `json:"state"`
	Reason    string     `json:"reason"`
}

// Place is one address on the map.
type Place struct {
	Host   string `json:"host"`
	URL    string `json:"url"`
	Secure bool   `json:"secure"`
	// The character the address belongs to (empty if none).
	AppID      string `json:"appId"`
	AppName    string `json:"appName"`
	Initials   string `json:"initials"`
	ColorIndex *int   `json:"colorIndex"`
	// Certificate is nil without cert-manager or when no Certificate
	// covers the host.
	Certificate *CertView `json:"certificate"`
}

// placeHost is a host found on a route, before it is matched to a
// character and a certificate.
type placeHost struct {
	host       string
	namespace  string
	secure     bool
	secretName string
	appID      string
}

// matchCertificate finds the Certificate behind a host: first by the TLS
// Secret named in the Ingress (exact), then by a DNS name, including a
// wildcard like *.home.arpa.
func matchCertificate(h placeHost, certs []Certificate) *Certificate {
	if h.secretName != "" {
		for i := range certs {
			if certs[i].Namespace == h.namespace && certs[i].SecretName == h.secretName {
				return &certs[i]
			}
		}
	}
	var wildcard *Certificate
	for i := range certs {
		for _, dns := range certs[i].DNSNames {
			if dns == h.host {
				return &certs[i]
			}
			if wildcard == nil && coversWildcard(dns, h.host) {
				wildcard = &certs[i]
			}
		}
	}
	return wildcard
}

// coversWildcard reports whether pattern "*.example" covers host: exactly
// one label in place of the star, as in TLS.
func coversWildcard(pattern, host string) bool {
	suffix, ok := strings.CutPrefix(pattern, "*.")
	if !ok {
		return false
	}
	label, rest, found := strings.Cut(host, ".")
	return found && label != "" && rest == suffix
}

// buildPlaces turns route hosts into map places, one per host.
func buildPlaces(hosts []placeHost, apps map[string]*App, certs []Certificate, withCerts bool, now time.Time) []Place {
	byHost := map[string]*Place{}
	var order []string
	for _, h := range hosts {
		p, seen := byHost[h.host]
		if !seen {
			p = &Place{Host: h.host}
			byHost[h.host] = p
			order = append(order, h.host)
		}
		p.Secure = p.Secure || h.secure
		if p.AppID == "" && h.appID != "" {
			if app := apps[h.appID]; app != nil {
				p.AppID, p.AppName, p.Initials, p.ColorIndex = app.ID, app.Name, app.Initials, app.ColorIndex
			}
		}
		if withCerts && p.Certificate == nil {
			if c := matchCertificate(h, certs); c != nil {
				p.Certificate = &CertView{
					Namespace: c.Namespace, Name: c.Name, NotAfter: c.NotAfter,
					State: CertState(*c, now), Reason: c.ReadyReason,
				}
			}
		}
	}

	out := make([]Place, 0, len(order))
	for _, host := range order {
		p := byHost[host]
		scheme := "http://"
		if p.Secure {
			scheme = "https://"
		}
		p.URL = scheme + host
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b Place) int { return strings.Compare(a.Host, b.Host) })
	return out
}
