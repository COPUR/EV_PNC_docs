# ADR-0025: TRIZ Architectural Contradiction Register

- **Status:** Proposed (PLT-30 | Owner: Architect agent | Iteration: I3 | Points: 2)
- **Traceability:** `UC-PLT-31` / `PLT-FS-08` / `PLT-F39`
- **Gherkin:** `docs/pilot/acceptance/plt/39_triz_contradiction_register_adr.feature`
- **Machine-readable register:** `docs/adr/0025-triz-contradiction-register.csv`

## Context

The EV_PNC platform faces six recurring architectural tensions where optimizing one quality attribute naively degrades another. Rather than accepting ad-hoc compromises, we record each contradiction using TRIZ separation principles (**time**, **space**, **condition**, or **system**) so every squad implements the same resolution consistently.

## Decision: Architectural Contradiction Register

| # | Contradiction | Prime Benefit | Ultimate Goal | Chosen Resolution | Separation Principle |
| --- | --- | --- | --- | --- | --- |
| 1 | **Transparent guest price vs margin** | Upfront price clarity for ad-hoc drivers with zero surprise fees | Sustainable eMSP/CPO unit economics while maximizing guest conversion | Display all-in per-kWh guest price upfront (ADR-0006) while capturing margin via wholesale roaming tiers and off-peak energy optimization rather than hidden surcharges. | `condition` |
| 2 | **Data freshness vs API load** | Accurate live charger availability and tariff status for route planning | Sub-minute corridor freshness without exhausting CPO API rate limits | Separate hot corridor chargers (event-driven OCPI push + short Redis TTL) from cold urban chargers (longer polling interval and cached read-through). | `space` |
| 3 | **Revocation within 15 min vs decision p95 50 ms** | Rapid enforcement of revoked consents and blocked tokens within 15 minutes | Sub-50 ms p95 authorization decision latency at the edge | Serve authorization decisions from local in-memory/Redis decision cache (p95 < 50 ms) while pushing revocation events asynchronously via Kafka/Redis pub-sub within 15 minutes. | `time` |
| 4 | **Zero-interaction Plug&Charge vs clear consent** | Effortless plug-and-charge experience with zero driver taps at the charger | Explicit KVKK-compliant informed consent before any data sharing or billing | Capture explicit consent once during contract/vehicle onboarding in the app or e-Devlet (time T0) so every subsequent ISO 15118 charging session runs zero-interaction (time T1..Tn). | `time` |
| 5 | **Corridor breadth vs pilot capacity** | End-to-end national corridor coverage across major Turkish highways | Delivering a reliable pilot within fixed squad and operational capacity | Focus pilot launch on one high-traffic anchor corridor with tiered Wave-1..3 CPO onboarding while keeping the platform schema multi-operator from day one. | `space` |
| 6 | **Hub dependence vs independence** | Fast initial roaming reach via Hubject and GIREVE hubs | Long-term resilience and unit-cost control without single-hub lock-in | Isolate hub protocols (OICP/eMIP) behind an edge translation port (ADR-0001/ADR-0005) while onboarding non-hub Turkish CPOs via direct bilateral OCPI 2.2.1. | `system` |

## Consequences

- Every service design review and PR affecting pricing, caching, consent decisioning, Plug&Charge onboarding, pilot scope, or roaming hubs references ADR-0025.
- Automated CI validation (`trizadr-check`) enforces that all 6 contradictions remain complete and use a valid TRIZ separation principle (`time`, `space`, `condition`, or `system`).

## Automated Validation

Run from `tools/`:

```bash
go run ./cmd/trizadr-check ../docs/adr/0025-triz-contradiction-register.csv --adr ../docs/adr/0025-triz-architectural-contradiction-register.md
```
