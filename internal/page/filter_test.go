package page

import (
	"testing"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestParseAnnotation(t *testing.T) {
	k, v := ParseAnnotation("homestart.io/enable")
	if k != "homestart.io/enable" || v != "" {
		t.Fatalf("key-only: %q %q", k, v)
	}
	k, v = ParseAnnotation("homestart.io/enable=true")
	if k != "homestart.io/enable" || v != "true" {
		t.Fatalf("key=value: %q %q", k, v)
	}
}

func TestFilterHosts(t *testing.T) {
	cls := "lan-ingress"
	ing := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "web",
			Namespace:   "apps",
			Annotations: map[string]string{"homestart.io/enable": "true"},
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: &cls,
			TLS: []networkingv1.IngressTLS{{
				Hosts: []string{"app.example.lan"},
			}},
			Rules: []networkingv1.IngressRule{
				{Host: "app.example.lan"},
				{Host: "plain.example.lan"},
				{Host: "app.other.test"},
			},
		},
	}
	f := Filter{HostSuffix: ".example.lan", RequireTLS: true, IngressClass: "lan-ingress"}
	got := f.Hosts(ing)
	if len(got) != 1 || got[0] != "app.example.lan" {
		t.Fatalf("suffix+tls+class: %v", got)
	}

	f.RequireTLS = false
	got = f.Hosts(ing)
	if len(got) != 2 {
		t.Fatalf("want 2 hosts without tls filter, got %v", got)
	}

	f.RequireTLS = true
	f.AnnoKey, f.AnnoValue = ParseAnnotation("homestart.io/enable=true")
	got = f.Hosts(ing)
	if len(got) != 1 {
		t.Fatalf("annotation: %v", got)
	}
	f.AnnoValue = "nope"
	if got = f.Hosts(ing); len(got) != 0 {
		t.Fatalf("wrong annotation value still listed: %v", got)
	}
}

func TestSplitSecret(t *testing.T) {
	ns, name, err := splitSecret("cert-namespace/my-ca-secret")
	if err != nil || ns != "cert-namespace" || name != "my-ca-secret" {
		t.Fatalf("got %q %q %v", ns, name, err)
	}
	if _, _, err := splitSecret("noslash"); err == nil {
		t.Fatal("expected error")
	}
}
