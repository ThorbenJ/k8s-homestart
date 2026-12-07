package page

import (
	"strings"

	networkingv1 "k8s.io/api/networking/v1"
)

const (
	hintAnno  = "homestart.io/hint"
	titleAnno = "homestart.io/title"
)

// Hint is a one-line description of what sits behind an Ingress.
func Hint(ing *networkingv1.Ingress) string {
	if ing == nil {
		return ""
	}
	if v := strings.TrimSpace(ing.Annotations[hintAnno]); v != "" {
		return v
	}
	if v := strings.TrimSpace(ing.Annotations[titleAnno]); v != "" {
		return v
	}
	if v := strings.TrimSpace(ing.Labels["app.kubernetes.io/name"]); v != "" {
		return v
	}
	if svc := firstBackend(ing); svc != "" {
		return svc
	}
	return ing.Namespace + "/" + ing.Name
}

func firstBackend(ing *networkingv1.Ingress) string {
	if ing.Spec.DefaultBackend != nil && ing.Spec.DefaultBackend.Service != nil {
		return ing.Spec.DefaultBackend.Service.Name
	}
	for _, rule := range ing.Spec.Rules {
		if rule.HTTP == nil {
			continue
		}
		for _, p := range rule.HTTP.Paths {
			if p.Backend.Service != nil && p.Backend.Service.Name != "" {
				return p.Backend.Service.Name
			}
		}
	}
	return ""
}
