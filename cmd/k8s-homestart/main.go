package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/thorbenj/k8s-homestart/internal/page"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("k8s-homestart: ")

	lanEn := envBool("HOMESTART_LAN_ENABLED", true)
	pubEn := envBool("HOMESTART_PUBLIC_ENABLED", true)
	trustEn := envBool("HOMESTART_TRUST_ENABLED", true)
	lanTLS := envBool("HOMESTART_LAN_REQUIRE_TLS", true)
	pubTLS := envBool("HOMESTART_PUBLIC_REQUIRE_TLS", true)

	lanLabel := envOr("HOMESTART_LAN_LABEL", "Internal LAN")
	lanSuffix := os.Getenv("HOMESTART_LAN_HOST_SUFFIX")
	lanClass := os.Getenv("HOMESTART_LAN_INGRESS_CLASS")
	lanAnno := os.Getenv("HOMESTART_LAN_ANNOTATION")

	pubLabel := envOr("HOMESTART_PUBLIC_LABEL", "Public Services")
	pubSuffix := os.Getenv("HOMESTART_PUBLIC_HOST_SUFFIX")
	pubClass := os.Getenv("HOMESTART_PUBLIC_INGRESS_CLASS")
	pubAnno := os.Getenv("HOMESTART_PUBLIC_ANNOTATION")

	trustLabel := envOr("HOMESTART_TRUST_LABEL", "Setup trust")
	caSecrets := os.Getenv("HOMESTART_TRUST_CA_SECRETS")

	cfg := page.Config{
		Listen:     envOr("HOMESTART_LISTEN", ":8080"),
		Kubeconfig: os.Getenv("HOMESTART_KUBECONFIG"),
		TrustOn:    trustEn,
		TrustLabel: trustLabel,
	}
	flag.StringVar(&cfg.Listen, "listen", cfg.Listen, "listen address (HOMESTART_LISTEN)")
	flag.StringVar(&cfg.Kubeconfig, "kubeconfig", cfg.Kubeconfig, "kubeconfig path (HOMESTART_KUBECONFIG)")

	flag.BoolVar(&lanEn, "lan-enabled", lanEn, "show Internal LAN tab (HOMESTART_LAN_ENABLED)")
	flag.StringVar(&lanLabel, "lan-label", lanLabel, "Internal LAN tab label (HOMESTART_LAN_LABEL)")
	flag.StringVar(&lanSuffix, "lan-host-suffix", lanSuffix, "Internal LAN host suffix (HOMESTART_LAN_HOST_SUFFIX)")
	flag.BoolVar(&lanTLS, "lan-require-tls", lanTLS, "Internal LAN require spec.tls (HOMESTART_LAN_REQUIRE_TLS)")
	flag.StringVar(&lanClass, "lan-ingress-class", lanClass, "Internal LAN ingress class (HOMESTART_LAN_INGRESS_CLASS)")
	flag.StringVar(&lanAnno, "lan-annotation", lanAnno, "Internal LAN annotation filter (HOMESTART_LAN_ANNOTATION)")

	flag.BoolVar(&pubEn, "public-enabled", pubEn, "show Public Services tab (HOMESTART_PUBLIC_ENABLED)")
	flag.StringVar(&pubLabel, "public-label", pubLabel, "Public Services tab label (HOMESTART_PUBLIC_LABEL)")
	flag.StringVar(&pubSuffix, "public-host-suffix", pubSuffix, "Public Services host suffix (HOMESTART_PUBLIC_HOST_SUFFIX)")
	flag.BoolVar(&pubTLS, "public-require-tls", pubTLS, "Public Services require spec.tls (HOMESTART_PUBLIC_REQUIRE_TLS)")
	flag.StringVar(&pubClass, "public-ingress-class", pubClass, "Public Services ingress class (HOMESTART_PUBLIC_INGRESS_CLASS)")
	flag.StringVar(&pubAnno, "public-annotation", pubAnno, "Public Services annotation filter (HOMESTART_PUBLIC_ANNOTATION)")

	flag.BoolVar(&trustEn, "trust-enabled", trustEn, "show Setup trust tab (HOMESTART_TRUST_ENABLED)")
	flag.StringVar(&trustLabel, "trust-label", trustLabel, "Setup trust tab label (HOMESTART_TRUST_LABEL)")
	flag.StringVar(&caSecrets, "trust-ca-secrets", caSecrets, "CA secrets namespace/name[,ns/name:Label] (HOMESTART_TRUST_CA_SECRETS)")
	flag.Parse()

	cas, err := page.ParseCASecrets(caSecrets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "k8s-homestart: %v\n", err)
		os.Exit(2)
	}
	cfg.LAN = page.ListTab{
		Enabled: lanEn,
		Label:   lanLabel,
		Filter:  page.MakeFilter(lanSuffix, lanClass, lanAnno, lanTLS),
	}
	cfg.Public = page.ListTab{
		Enabled: pubEn,
		Label:   pubLabel,
		Filter:  page.MakeFilter(pubSuffix, pubClass, pubAnno, pubTLS),
	}
	cfg.TrustOn = trustEn
	cfg.TrustLabel = trustLabel
	cfg.CAs = cas

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := page.Run(ctx, cfg); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
