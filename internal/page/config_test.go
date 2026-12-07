package page

import "testing"

func TestParseCASecrets(t *testing.T) {
	got, err := ParseCASecrets("cert-namespace/my-ca-secret:LAN CA, other/root")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len %d", len(got))
	}
	if got[0].Namespace != "cert-namespace" || got[0].Name != "my-ca-secret" || got[0].Display != "LAN CA" {
		t.Fatalf("first: %+v", got[0])
	}
	if got[0].ID != "cert-namespace-my-ca-secret" {
		t.Fatalf("id %q", got[0].ID)
	}
	if got[1].Display != "root" || got[1].ID != "other-root" {
		t.Fatalf("second: %+v", got[1])
	}
}

func TestParseCASecretsEmpty(t *testing.T) {
	got, err := ParseCASecrets("  ")
	if err != nil || got != nil {
		t.Fatalf("%v %v", got, err)
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := Config{}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected error when no tabs")
	}
	cfg.TrustOn = true
	if err := cfg.validate(); err == nil {
		t.Fatal("expected error when trust on without CAs")
	}
	cfg.CAs = []CARef{{Namespace: "n", Name: "s", ID: "n-s"}}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
	if p := cfg.firstPath(); p != "/trust" {
		t.Fatalf("firstPath %s", p)
	}
}
