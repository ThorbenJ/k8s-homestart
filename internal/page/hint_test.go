package page

import (
	"testing"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestHint(t *testing.T) {
	ing := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web",
			Namespace: "apps",
			Labels:    map[string]string{"app.kubernetes.io/name": "nextcloud"},
		},
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{{
				Host: "files.example.lan",
				IngressRuleValue: networkingv1.IngressRuleValue{
					HTTP: &networkingv1.HTTPIngressRuleValue{
						Paths: []networkingv1.HTTPIngressPath{{
							Backend: networkingv1.IngressBackend{
								Service: &networkingv1.IngressServiceBackend{Name: "web-svc"},
							},
						}},
					},
				},
			}},
		},
	}
	if g := Hint(ing); g != "nextcloud" {
		t.Fatalf("label: %q", g)
	}
	ing.Annotations = map[string]string{hintAnno: "Family files"}
	if g := Hint(ing); g != "Family files" {
		t.Fatalf("anno: %q", g)
	}
}
