package page

import (
	"strings"

	networkingv1 "k8s.io/api/networking/v1"
)

// Filter selects which Ingress hosts appear on the page.
// All fields come from process env/args; empty means "do not filter on this".
type Filter struct {
	HostSuffix   string
	RequireTLS   bool
	IngressClass string
	AnnoKey      string
	AnnoValue    string // empty + AnnoKey set → key must be present
}

// ParseAnnotation turns "key" or "key=value" into filter fields.
func ParseAnnotation(spec string) (key, value string) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", ""
	}
	k, v, ok := strings.Cut(spec, "=")
	if !ok {
		return spec, ""
	}
	return k, v
}

// Hosts returns HTTPS (or all) hosts on ing that pass f.
func (f Filter) Hosts(ing *networkingv1.Ingress) []string {
	if ing == nil {
		return nil
	}
	if f.IngressClass != "" {
		class := ""
		if ing.Spec.IngressClassName != nil {
			class = *ing.Spec.IngressClassName
		}
		if class == "" {
			class = ing.Annotations["kubernetes.io/ingress.class"]
		}
		if class != f.IngressClass {
			return nil
		}
	}
	if f.AnnoKey != "" {
		got, ok := ing.Annotations[f.AnnoKey]
		if !ok {
			return nil
		}
		if f.AnnoValue != "" && got != f.AnnoValue {
			return nil
		}
	}

	tls := map[string]struct{}{}
	for _, t := range ing.Spec.TLS {
		for _, h := range t.Hosts {
			tls[h] = struct{}{}
		}
	}

	var out []string
	seen := map[string]struct{}{}
	for _, rule := range ing.Spec.Rules {
		h := rule.Host
		if h == "" {
			continue
		}
		if f.HostSuffix != "" && !strings.HasSuffix(h, f.HostSuffix) {
			continue
		}
		if f.RequireTLS {
			if _, ok := tls[h]; !ok {
				continue
			}
		}
		if _, ok := seen[h]; ok {
			continue
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}
	return out
}
