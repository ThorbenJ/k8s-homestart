# k8s-homestart

A small in-cluster HTTP page with three optional tabs:

1. **Internal LAN** — live Ingress hosts matching that tab’s filters
2. **Public Services** — the same, with a second filter set
3. **Setup trust** — publish configured TLS Secrets as CA files (PEM, DER, Apple profile)

Each tab can be turned off. Labels and filters are environment variables or flags on the Deployment. Enable at least one tab. The app does not issue certificates; it only lists Ingresses and serves CA bytes from Secrets you point at.

## Config

All settings are flags or env vars. The Deployment manifest is the config. See `deploy/k8s/example.yaml`.

| Env | Flag | Default |
| --- | --- | --- |
| `HOMESTART_LISTEN` | `--listen` | `:8080` |
| `HOMESTART_KUBECONFIG` | `--kubeconfig` | in-cluster, then `~/.kube/config` |
| `HOMESTART_LAN_ENABLED` | `--lan-enabled` | `true` |
| `HOMESTART_LAN_LABEL` | `--lan-label` | `Internal LAN` |
| `HOMESTART_LAN_HOST_SUFFIX` | `--lan-host-suffix` | (none) |
| `HOMESTART_LAN_REQUIRE_TLS` | `--lan-require-tls` | `true` |
| `HOMESTART_LAN_INGRESS_CLASS` | `--lan-ingress-class` | (none) |
| `HOMESTART_LAN_ANNOTATION` | `--lan-annotation` | (none) `key` or `key=value` |
| `HOMESTART_PUBLIC_ENABLED` | `--public-enabled` | `true` |
| `HOMESTART_PUBLIC_LABEL` | `--public-label` | `Public Services` |
| `HOMESTART_PUBLIC_HOST_SUFFIX` | `--public-host-suffix` | (none) |
| `HOMESTART_PUBLIC_REQUIRE_TLS` | `--public-require-tls` | `true` |
| `HOMESTART_PUBLIC_INGRESS_CLASS` | `--public-ingress-class` | (none) |
| `HOMESTART_PUBLIC_ANNOTATION` | `--public-annotation` | (none) |
| `HOMESTART_TRUST_ENABLED` | `--trust-enabled` | `true` |
| `HOMESTART_TRUST_LABEL` | `--trust-label` | `Setup trust` |
| `HOMESTART_TRUST_CA_SECRETS` | `--trust-ca-secrets` | required if trust is on |

`HOMESTART_TRUST_CA_SECRETS` is a comma-separated list of `namespace/name` or `namespace/name:Display Name`. Each Secret is a `kubernetes.io/tls` object; the app uses `ca.crt` if present, otherwise `tls.crt`.

If a list tab is enabled with no suffix/class/annotation filters, every matching Ingress host is listed. Charts do not have to opt in.

Optional Ingress hint, first match: annotation `homestart.io/hint`, then `homestart.io/title`, then label `app.kubernetes.io/name`, then backend Service name, then `namespace/name`.

## Paths

| Path | |
| --- | --- |
| `/` | Redirect to the first enabled tab |
| `/internal` | Internal LAN |
| `/public` | Public Services |
| `/trust` | Setup trust |
| `/ca/<id>.crt` | PEM |
| `/ca/<id>.cer` | DER |
| `/ca/<id>.mobileconfig` | Apple profile |
| `/healthz` | Liveness |

`<id>` is a slug of `namespace-name` for that CA Secret. Serve `/trust` over HTTP as well as HTTPS so a browser that does not yet trust the CA can still download it.

RBAC in the example: ClusterRole `get,list,watch` on Ingresses; Role `get,list,watch` on each named CA Secret in its namespace.

## Container

Debian images (`golang:1.27-bookworm` build, `debian:bookworm-slim` runtime). Pushing a git tag builds `linux/amd64` and `linux/arm64` to `ghcr.io/<github-owner>/k8s-homestart:<tag>` and `:latest`:

- `v2026.12.07`, `v2026.12.07b` (`v*.*.*` / `v**`; GitHub globs, `*` does not match `.`)

Mark the GHCR package public if clusters pull without a secret.

## License

Copyright (C) 2026 ThorbenJ

GNU Lesser General Public License version 2.1. See `LICENSE`.
