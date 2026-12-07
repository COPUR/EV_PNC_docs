# Architecture decision records

One numbering for the whole EV_PNC platform. ADRs `0008`–`0015` live under `docs/architecture/kafka-backend/adr/` and `0019` lives under `docs/architecture/vehicle-integration/adr/`. The next free number is **ADR-0026**.

| ADR | Title | Status |
|---|---|---|
| [0001](0001-translate-at-the-edge.md) | Translate hub protocols at the edge into one canonical model | proposed |
| [0002](0002-hubject-online-emp.md) | Connect to Hubject as an online EMP | proposed |
| [0003](0003-plugcharge-port.md) | One Plug&Charge port, two ecosystem adapters | accepted (2026-10-25) |
| [0004](0004-echx-ocpi-only.md) | Connect to e-clearing.net over OCPI 2.2.1 only | proposed |
| [0005](0005-hub-sequencing.md) | Asymmetric parallel hub sequencing for the pilot | accepted |
| [0006](0006-guest-pricing.md) | Guest (AD_HOC_USER) price = B2B cost + fixed margin + VAT, TL/kWh only | accepted, conditional on TR-01 |
| [0020](0020-turkiye-dual-region-managed-k8s-hosting.md) | Adopt Türkiye dual-region Managed Kubernetes (`tr-istanbul-1` + `tr-ankara-1`) for `P1-02` | accepted (2026-11-30) |
| [0021](0021-zero-python-enterprise-stack-guardrail.md) | Zero-Python enterprise stack guardrail across platform services, contracts, analytics, simulators, and tooling | accepted (2026-12-02) |
| [0022](0022-redis-caching-pubsub-streams-tracing-resilience-guardrail.md) | Redis caching, Pub/Sub vs Streams, webhook durability, and distributed tracing guardrail | accepted (2026-12-02) |
| [0023](0023-kafka-strimzi-kraft-consumer-resilience-and-tracing-guardrail.md) | Kafka 4.3.2 KRaft, Strimzi 1.3.1, consumer resilience, and OpenTelemetry tracing guardrail | accepted (2026-12-02) |
| [0024](0024-adr-0021-amendment-portfolio-python-decision.md) | Portfolio Compiler & Serverless Python Boundary (ADR-0021 Amendment Decision) | accepted (2026-12-02 · Go 1.27 Port <= 2027-01-01) |
| [0025](0025-supply-chain-sbom-policy-as-code-and-high-cve-sla.md) | Supply-Chain Security (SHA Pinning, SBOM/Provenance, Policy-as-Code), MongoDB LTS Lifecycle, and HIGH CVE SLA | accepted (2026-12-02) |

ADR-0001 to 0006 come from the roaming hub analysis (`roaming-hubs/specs/adr/`) and are copied here unchanged. From now on they live here only.

## How to add one

1. Copy [template.md](template.md) to `NNNN-short-title.md` with the next number.
2. Add a row to the table above.
3. Open a PR. The decision is accepted when the product owner (or the architect for technical-only decisions) approves it; set the status and date.
4. Never edit an accepted ADR's decision. Supersede it with a new ADR and mark the old one `superseded by ADR-NNNN`.

Decisions that need an ADR: a change to the canonical model (EV_PNC_ocpi-model), a new or changed hub contract pin, a new component or repo boundary, anything that changes a gate criterion.
