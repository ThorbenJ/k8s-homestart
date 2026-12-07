package page

import (
	"fmt"
	"strings"
	"unicode"
)

// ListTab is one Ingress-list tab (internal or public).
type ListTab struct {
	Enabled bool
	Label   string
	Path    string
	Filter  Filter
}

// CARef is one Secret to publish on the trust tab.
type CARef struct {
	Namespace string
	Name      string
	Display   string
	ID        string
}

// Config is process configuration from flags and env.
type Config struct {
	Listen     string
	Kubeconfig string
	LAN        ListTab
	Public     ListTab
	TrustOn    bool
	TrustLabel string
	CAs        []CARef
}

func (c Config) validate() error {
	c.LAN.Path = "/internal"
	c.Public.Path = "/public"
	if !c.LAN.Enabled && !c.Public.Enabled && !c.TrustOn {
		return fmt.Errorf("enable at least one tab (LAN, public, or trust)")
	}
	if c.TrustOn && len(c.CAs) == 0 {
		return fmt.Errorf("trust tab enabled: set --trust-ca-secrets / HOMESTART_TRUST_CA_SECRETS")
	}
	return nil
}

func (c Config) firstPath() string {
	if c.LAN.Enabled {
		return "/internal"
	}
	if c.Public.Enabled {
		return "/public"
	}
	return "/trust"
}

func (c Config) tabs(active string) []tabLink {
	var out []tabLink
	if c.LAN.Enabled {
		out = append(out, tabLink{Path: "/internal", Label: c.LAN.Label, Active: active == "internal"})
	}
	if c.Public.Enabled {
		out = append(out, tabLink{Path: "/public", Label: c.Public.Label, Active: active == "public"})
	}
	if c.TrustOn {
		out = append(out, tabLink{Path: "/trust", Label: c.TrustLabel, Active: active == "trust"})
	}
	return out
}

type tabLink struct {
	Path   string
	Label  string
	Active bool
}

// MakeFilter builds an Ingress filter from Deployment env/args.
func MakeFilter(suffix, class, annotation string, requireTLS bool) Filter {
	k, v := ParseAnnotation(annotation)
	return Filter{
		HostSuffix:   suffix,
		RequireTLS:   requireTLS,
		IngressClass: class,
		AnnoKey:      k,
		AnnoValue:    v,
	}
}

// ParseCASecrets parses "ns/name,ns/name:Label".
func ParseCASecrets(spec string) ([]CARef, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil
	}
	var out []CARef
	seen := map[string]int{}
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		ns, rest, ok := strings.Cut(part, "/")
		if !ok {
			return nil, fmt.Errorf("ca secret %q must be namespace/name or namespace/name:Label", part)
		}
		name, display, hasLabel := strings.Cut(rest, ":")
		ns, name = strings.TrimSpace(ns), strings.TrimSpace(name)
		if ns == "" || name == "" || strings.Contains(name, "/") {
			return nil, fmt.Errorf("ca secret %q must be namespace/name or namespace/name:Label", part)
		}
		if !hasLabel {
			display = name
		} else {
			display = strings.TrimSpace(display)
			if display == "" {
				display = name
			}
		}
		id := slug(ns + "-" + name)
		if n := seen[id]; n > 0 {
			id = fmt.Sprintf("%s-%d", id, n+1)
		}
		seen[id]++
		out = append(out, CARef{Namespace: ns, Name: name, Display: display, ID: id})
	}
	return out, nil
}

func slug(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "ca"
	}
	return out
}

func splitSecret(spec string) (ns, name string, err error) {
	spec = strings.TrimSpace(spec)
	ns, name, ok := strings.Cut(spec, "/")
	if !ok || ns == "" || name == "" || strings.Contains(name, "/") {
		return "", "", fmt.Errorf("ca-secret must be namespace/name, got %q", spec)
	}
	return ns, name, nil
}
