# Product Requirements Document (PRD): EV Navigator — Durable Polyglot Agentic EV Route Planner & Corridor Copilot

**Document ID:** `PRD-EV-NAV-001` · **Version:** `2.0.0` (Homogeneous Baseline — Decisions Dissolved) · **Date:** `2026-12-19`  
**Owning Programme:** Suite 8 — *Wallet PnC EV* (`EV_PNC_*`) · **Owning Squads:** `NAV` (Lead), `TEL`, `ROA`, `PAY`, `INV`, `PLT`, `SEC`  
**Independent Trust Anchor:** Suite 7 — *Consent EV PnC* (`EV_PnC_Consent_*`, `CON` Squad, strict `VAL-06` sponsor boundary)  
**Governing ADRs:** `ADR-0001`–`0007`, `ADR-0008`–`0015`, `ADR-0018`–`0024` · **Companion Artifacts:** [`ADR-0024`](../adr/0024-ev-navigator-polyglot-durable-agent-orchestration.md), [`navigator-stage6b-rpc-v1.yaml`](../contracts/openapi/navigator-stage6b-rpc-v1.yaml), [`ev-navigator-polyglot-orchestration.feature`](../pilot/acceptance/ev-navigator-polyglot-orchestration.feature)

> **Provenance & Redaction Conventions (`docs/index.md`):** Claims are tagged **(F)** sourced repository fact, **(K)** Product Owner directive (`2026-12-19`), or **(I)** architectural inference/ratified design baseline. Private repository topology (`EV_PNC_infra`, `ElectricCarPayment`), internal egress IPs, secrets, and the commercial `K6` hub cost ceiling are deliberately excluded.

---

## 1. Executive Summary & Architectural Synthesis

**EV Navigator** is the driver-facing intelligent corridor route planner and charging copilot of the `EV_PNC` neutral eMSP platform. It unites deterministic corridor optimization (`EV_PNC_planner`), live spatial charger telemetry (`EV_PNC_telemetry`), bilateral and multi-hub roaming (`EV_PNC_ocpi-emsp`, `EV_PNC_hub-gateway`), Plug & Charge policy control, localized tourist guest checkout (`NAV-2` / `TR-07`), loyalty, and GİB fiscal invoicing behind a **crash-resilient, polyglot, per-step durable multi-agent workflow (`EVNavigatorTripWorkflow`)**.

### 1.1 Resolved Architectural Baseline (Dissolved Product Owner Decisions)

All programme design questions have been resolved homogeneously into this baseline specification (`ADR-0024`):

| Decision Area | Ratified EV Navigator Baseline | Rationale & Governance Alignment |
|---|---|---|
| **1. Orchestrator Residence (K)** | **`EVNavigatorTripWorkflow` lives inside `COPUR/EV_PNC_planner`** (`internal/workflow` + `cmd/navigator-worker`, Go 1.27). | Matches `components_v2_1.csv` (`planner-server` already depends on `planner-api;telemetry-api;pricing-api;policy-api;ocpi-model`), avoids repo sprawl, and invokes `internal/dag.OptimizeCorridor` at `p95 = 0.36 ms` (`NAV-24`). |
| **2. User Consent & Residency (K / I)** | **Explicit, granular driver/guest consent is confirmed** across `roaming.share`, `vehicle.read`, `navigator.assist`, and optional `L-02` loyalty profiling, persisted in Suite 7 (`EV_PnC_Consent_registry`) and enforced fail-closed by `EV_PnC_Consent_decision`. Model inference runs via a **Türkiye-resident OpenAI-compatible self-hosted gateway** (`tr-istanbul-1`/`tr-ankara-1`, `ADR-0020`) with a consent-backed EU multi-lingual tier under `TR-05` (`RC-SFG-001..003`). | Satisfies KVKK Law No. 6698, `ADR-0013` zero-PII wire hygiene, `400`-day Türkiye WORM consent receipts, and `<= 15 min` revocation SLA (`RC-REV-003`). |
| **3. Durable Runtime & Polyglot Stack (I)** | **Temporal + Temporal Nexus** behind hexagonal ports (`WorkflowOrchestratorPort`, `TelemetryRpcPort`, `CommercialConciergeRpcPort`, `ModelInferencePort`), strictly enforcing **Zero-Python (`ADR-0021`)**: **Go 1.27** (`EV_PNC_planner`, `EV_PNC_telemetry`) ↔ **Java 26 + Spring Boot 4.1.2 + Spring AI** (`CommercialConciergeService`). | Realizes Demo 6b Axis 2 (cross-language polyglot per-step durability) natively across `EV_PNC`'s actual runtimes without vendor lock-in inside domain packages. |
| **4. Pricing & Resale Switch (I)** | Pilot launches in **`RESALE_ADR_0006`** (`merchantOfRecord = EMSP`, `marginBps = 1200` default `<= 2000 bps` cap, `K8 <= +15%` band) with runtime feature flag `pricing.mode` switching seamlessly to **`AGENCY_TR01_OPTION_E`** (`merchantOfRecord = CPO`, `agencyCommissionBps = 650` baseline). | Guarantees commercial continuity regardless of `TR-01` legal ruling without redeployment. |
| **5. GİB Invoicing & Loyalty Tax (I)** | `EV_PNC_invoicing` integrates a **licensed Türkiye GİB Private Integrator** (`e-Arşiv` B2C/guest + `e-Fatura` B2B) behind `GibInvoiceIssuerPort` (`V-01`). `EV_PNC_loyalty` defaults point burn to **`MPV_PAYMENT`** (post-VAT payment instrument) with configurable per-campaign `DISCOUNT_PRE_VAT`. | Prevents VAT-base ambiguity under VUK/KDV Kanunu and keeps dual-event join (`CDR + CAPTURED`) deterministic per `paymentId`. |
| **6. Vehicle Telemetry & Pricing Module (I)** | Official OEM telemetry (`ADR-0019`) runs in **`EV_PNC_vehicle-gateway`** (Go 1.27, EU entity billing route for Tesla Fleet API, streaming over polling) emitting `ev.vehicle.soc-observed.v1` keyed by `vehicleRef`; non-API vehicles use `document_verified` binding + manual/Android Auto SoC with conservative `socConfidence` decay. Wave 2 `pricing-api` runs as an isolated module inside **`EV_PNC_payments`** (extracting above `500 RPS`). | Minimizes Wave 2 operational overhead while honoring strict bounded-context ports and `ADR-0013` privacy rules. |

---

## 2. In-Depth Domain & Problem Analysis

### 2.1 Structural Bottlenecks on the İstanbul–Bodrum EV Corridor

Long-distance EV travel on Türkiye's primary holiday spine (`M`: İstanbul → O-5 → Manisa/İzmir → Söke → Milas → Bodrum + Didim, plus alternative families `A1`–`A4`) fails under conventional single-shot navigation tools for six coupled engineering reasons **(F)**:

1. **Objective-Function Mismatch:** Nearest-charger heuristics ignore queueing and simultaneous-session power sharing. A `180 kW` O-5 Oksijen hub with a `28`-minute summer queue and `35%` power-sharing derating costs `42+` minutes more than a `12 km` `A3` Aydın inland detour (`CP-NAV-001`, `CP-NAV-004`).
2. **Telemetry Staleness & Data Asymmetry:** EPDK's Şarj@TR publishes static station lists without a public real-time occupancy API (`TR-08`, **(F)**). Live status must fuse bilateral OCPI (`EV_PNC_ocpi-emsp`) and roaming hubs (`EV_PNC_hub-gateway`), enforcing a strict `15`-minute freshness cut-off (`LIVE` vs `STALE`/`UNKNOWN`, `CP-DATA-001`) blended with seasonal weekday/hour occupancy baselines (`CP-IDLE-001`).
3. **Physics & Topology Edge Cases:** Sparse segments (`A1` Çanakkale) require a non-negotiable `>= 15%` arrival SoC floor and explicit Gelibolu ferry-wait vs. 1915 Çanakkale Bridge toll comparisons (`CP-NAV-004`, `CP-NAV-005`). Summer climbs into `A4` Bodrum add measurable air-conditioning load (`CP-NAV-002`).
4. **Multi-Channel Commercial Fragmentation:** A single corridor EVSE may be reachable via Hubject OICP, bilateral OCPI 2.2.1, or `AD_HOC_USER` guest checkout, with different B2B tariffs and physical `>= 50 kW` POS pricing (`CP-ACCESS-001..002`, `NAV-2`). Tourists (`tr`/`en`/`de`/`nl`) abandon flows requiring Turkish mobile verification, TCKN, or opaque currency conversion (`KPI-5`).
5. **Plug & Charge Certificate Pool Friction:** ISO 15118 automatic start fails silently whenever the CPO queries a different Certificate Pool (CCP) than the eMSP (`CP-PNC-002`). Drivers need immediate, same-screen fallback to `APP_USER` or `AD_HOC_USER` without unplugging or losing their locked quote.
6. **Multi-Hour Stateful Resilience Gap:** An İstanbul–Bodrum trip runs `7`–`10` hours across cellular dead zones, en-route charger outages, rolling Kubernetes deployments (`ADR-0020`), and asynchronous Human-in-the-Loop (HITL) decisions (detour approval, 3DS challenges). Stateless request-response APIs drop trip state, while coarse single-activity agent loops risk re-executing expensive model calls or duplicating payment holds after worker restarts.

### 2.2 Quantitative Capacity, Latency & Cost Model (Pilot vs. National Scale)

| Workload Dimension | İstanbul–Bodrum Pilot (Wave 2) | National Scale Target (Wave 4) | Architectural Consequence |
|---|---|---|---|
| **Corridor EVSE Footprint** | `>= 120` verified EVSEs (`>= 45` DC `>= 150 kW`, `K1`) across `M`, `A1`–`A4` | `25,000+` EVSEs nationally | PostGIS GiST `2 km` corridor index + H3 res-8 spatial blocking (`ADR-0015`) |
| **Telemetry Ingest Rate (F)** | `~4 msg/s` (`ADR-0012` §4) | `100`–`200 msg/s` (1–2 status channels/socket) | Go 1.27 `EV_PNC_telemetry` handles >`10×` headroom on 2 pods; `12`-partition compacted Kafka topic |
| **5-Family 500 km DP Re-Plan (F)** | **Measured `p95 = 0.3619 ms`** (`0.8176 ms` p99) bench; `1.51 ms` `-race` (`NAV-24`) | Target `p95 <= 1,000 ms` (`ADR-0015`, `X-10`) | Colocating `EVNavigatorTripWorkflow` in `EV_PNC_planner` keeps DP computation <`0.2%` of total re-plan budget |
| **Active Concurrent Trips** | `50`–`500` concurrent peak holiday trips | `25,000+` concurrent active trips | Durable Temporal workflows sleep at `0` active CPU while awaiting telemetry or HITL signals |
| **Consent PDP Authorization (F)** | `p95 <= 50 ms` (`EV_PnC_Consent_testkit`) | `p95 <= 50 ms` (`<= 0.5 s` internal authorize budget, `AP-5`) | Event-fed local read cache (Caffeine L1 + Valkey L2) backed by `ev.consent.grant-changed.v1`; **fail-closed** if truth store unreachable |
| **AI Model Budget per Trip (I)** | `1`–`3` inference calls per trip (plan + max `2` en-route narrations); hard cap `<= 6` model steps/workflow | Bounded token/step ceiling per trip; deterministic fallback if inference gateway degrades | Prevents runaway agent loops; deterministic `POST /v1/plan` remains 100% functional even with AI narration disabled via kill switch |

### 2.3 Repository Ecosystem & BDAT Alignment

EV Navigator integrates cleanly across all 14 Suite 8 repositories and 6 independent Suite 7 repositories **(F)**:

- **Business Layer:** Unifies `F1`–`F8` pilot capabilities (`scope.md`), `32` existing `CP-*` requirements (`spec.md`), `28` `RC-LOY-*` loyalty rules (`EV_PNC_loyalty`), and `31` `RC-*` consent rules (`EV_PnC_Consent_docs`).
- **Data Layer:** Strictly enforces `ADR-0010` CloudEvents envelopes (`ce_id`, `ce_type`, `ce_source`, `correlationid`, `traceparent`, `dataclass`), `ADR-0013` zero-PII logs/events, `ADR-0011` transactional outbox + `(consumer, ce_id)` idempotency, integer minor units (`TRY` kuruş / `EUR` cents), and `EV_PNC_ocpi-model` Published Language (`Go 1.27` structs + `Java 26` records).
- **Application Layer:** Preserves `components_v2_1.csv` acyclic dependency graph (`0` cycles, `0` SDP violations verified by `packaging-check --strict`) by keeping `EVNavigatorTripWorkflow` inside `EV_PNC_planner` (`planner-server`) and communicating with Java 26 commercial services across the `commercial-concierge` Nexus service boundary.
- **Technology Layer:** Enforces `ADR-0012 rev 0.5` (Go 1.27 + Java 26 + Spring Boot 4.1.2 MVC virtual threads + React Native TS), `ADR-0020` Türkiye dual-region K8s (`tr-istanbul-1` active + `tr-ankara-1` standby, `RPO <= 5 min`), `ADR-0021` Zero-Python CI gate, `ADR-0022` 3-tier Redis durability, and `ADR-0023` Strimzi 1.3.1 / Kafka 4.3.2 KRaft hardening.

### 2.4 Algorithmic & Optimization Trade-Off Analysis (`ADR-0015`)

`EV_PNC_planner` (`internal/dag/optimizer.go`) solves corridor charging stop selection as a forward-ordered **layered-DAG dynamic programme** over states $(i, b)$ where $i \in \{0, \dots, N+1\}$ indexes corridor sites sorted by route kilometre and $b$ indexes discretized arrival State-of-Charge buckets (`5%` walking-skeleton buckets in `PLN-01`, configurable down to `2%` per `ADR-0015` §1) **(F)**:

1. **Conservative Feasibility Guarantee:** Energy drop $\Delta\text{SoC}(d)$ rounds **up** (`math.Ceil`) to the next bucket boundary, guaranteeing no floating-point optimism can strand a driver below `reserveSoC` (`>= 15%`).
2. **Time-Dependent Queue FIFO Property:** Allowing a driver to wait at a congested site keeps edge travel time FIFO, preserving optimal substructure under dynamic programming without expanding into NP-hard general-graph label explosion **(I)**.
3. **Why Not General Dijkstra, Pareto Label-Setting, or CP-SAT in Wave 2:** Full-graph Dijkstra ignores DAG topological ordering; Pareto label-setting over continuous `(time, SoC)` is deferred unless recorded pilot replays show discretization error `> 2 min` (`ADR-0015` §2); CP-SAT/OR-Tools stays an optional bounded extension for multi-ferry timetable windows only.
4. **Why Sub-Millisecond Go DP Unlocks Agentic Orchestration:** Because `NAV-24` measured `0.3619 ms` p95 across 5 vehicle families on 40-charger 500 km corridors, `EVNavigatorTripWorkflow` can run parallel what-if counterfactuals across all 5 corridor families (`M`, `A1`–`A4`) inside one child workflow step before asking the AI model to narrate the trade-offs in `tr`/`en`/`de`/`nl`—achieving deterministic math with natural-language explainability.

---

## 3. Target Polyglot Multi-Agent Architecture (Demo 6b Realized in EV_PNC)

### 3.1 Demo Progression Mapped to EV Navigator Capabilities

| Stage | Pattern Origin | EV Navigator Realization | Durability & Language Boundary |
|---|---|---|---|
| **Stage 1–2** | Loop → Per-Step Durability | `EVNavigatorTripWorkflow` in `EV_PNC_planner` checkpoints every model call and DP call independently | Go 1.27 single-runtime per-step durability |
| **Stage 3** | External Tool Server | `EV_PNC_telemetry` invokes stateless Corridor Tool Server (weather, traffic, crossing wait, EPDK station list) as durable activities | Go 1.27 + standardized local/HTTP tool protocol |
| **Stage 4** | Human-in-the-Loop (HITL) | Durable `WaitCondition` / Signal gates for en-route detour confirmation (`CP-NAV-003`) and guest 3DS / KVKK consent (`NAV-2`) | Zero-CPU durable suspension + client query polling |
| **Stage 5** | Multi-Agent Orchestration | `EVNavigatorTripWorkflow` splits `CorridorRouteOptimizerWorkflow` (child workflow) and `CorridorTelemetryAgentWorkflow` (Nexus RPC) | Go 1.27 decoupled queues (`ev-planner-agent-tq`, `ev-telemetry-agent-tq`) |
| **Stage 6a** | Axis 1 (Framework Heterogeneity) | Contrasts per-step Go workflows against a coarse single-activity commercial wrapper on `ev-nav-orchestrator-tq` | Pedagogical/regression baseline proving coarse-wrapper replay risk |
| **Stage 6b (Production Target)** | **Axis 2 (Cross-Language Polyglot)** | `CommercialRoamingConciergeWorkflow` runs in **Java 26 + Spring Boot 4.1.2 + Spring AI** on `ev-commercial-concierge-tq` over Temporal Nexus (`commercial-concierge`) | **Go 1.27 ↔ Java 26 polyglot orchestration with end-to-end per-step durability** and zero shared code |

### 3.2 Component & Cross-Language Boundary Diagram

```mermaid
flowchart TD
    APP["Mobile App (React Native TS) / CarPlay / Android Auto / Demo UI"] --> GW["9-Pillar Edge API Gateway\n(JWT/OIDC, Rate Limit, W3C traceparent)"]
    GW -->|"POST /v1/navigator/trips\nPOST .../decisions"| ORCH["EVNavigatorTripWorkflow [EV_PNC_planner · Go 1.27]\nQueue: ev-nav-orchestrator-tq\nDurable HITL Gate + Multi-Specialist Fan-Out"]

    ORCH -->|"In-Boundary Child Workflow (Go 1.27)"| PLN["CorridorRouteOptimizerWorkflow [EV_PNC_planner · Go 1.27]\nQueue: ev-planner-agent-tq\nLayered-DAG DP (ADR-0015) + ev.trip.* Outbox"]
    ORCH -->|"Temporal Nexus RPC (Go 1.27 -> Go 1.27)\nEndpoint: corridor-telemetry"| TEL["CorridorTelemetryAgentWorkflow [EV_PNC_telemetry · Go 1.27]\nQueue: ev-telemetry-agent-tq\n2 km Index + 15-min Freshness + Queue/Power-Share"]
    ORCH -->|"Temporal Nexus RPC (Go 1.27 -> Java 26)\nEndpoint: commercial-concierge"| COM["CommercialRoamingConciergeWorkflow [Java 26 · Boot 4.1.2 · Spring AI]\nQueue: ev-commercial-concierge-tq\nPer-Step Durable Model + Domain Tool Loop"]

    TEL -->|"Durable Tool Activity"| TOOL["External Corridor Tool Server (Go 1.27)\nWeather + Traffic + Ferry Wait + EPDK List"]
    COM -->|"Per-Step Activity"| OCPI["EV_PNC_ocpi-emsp (Java 26)\nBilateral OCPI 2.2.1 + Single-Writer CDR"]
    COM -->|"Per-Step Activity"| HUB["EV_PNC_hub-gateway (Java 26)\nHubject OICP/OPCP + GIREVE OCPI/PNCP"]
    COM -->|"Per-Step Activity"| PAY["EV_PNC_payments + pricing-api (Java 26)\nADR-0006 / Option E Quotes + Idempotent Pre-Auth"]
    COM -->|"Per-Step Activity"| LOY["EV_PNC_loyalty & EV_PNC_invoicing (Java 26)\nMin-Heap Ledger + GIB V-01 Dual-Event Join"]
    COM -->|"Fail-Closed PDP (VAL-06 Boundary)"| PDP["Suite 7: EV_PnC_Consent_decision (Java 26)\nRegulator Consent PDP (p95 <= 50 ms)"]
    ORCH -->|"ModelInferencePort (Pseudonymous Only)"| LLM["Turkiye Hybrid Model Gateway\n(tr-istanbul-1 / tr-ankara-1 + TR-05 EU Tier)"]

    PLN -.->|"CloudEvents (ADR-0010/0023)"| KAFKA["Strimzi 1.3.1 / Kafka 4.3.2 KRaft"]
    TEL -.->|"ev.telemetry.*"| KAFKA
    OCPI -.->|"ev.roaming.*"| KAFKA
    PAY -.->|"ev.payment.*"| KAFKA
    LOY -.->|"ev.loyalty.* / ev.invoice.*"| KAFKA
    KAFKA -.->|"Read-Only Sink (PrivacyGuard)"| ANA["EV_PNC_pilot-analytics (Java 26)\nKPI-1..KPI-7 + K1/K8 Scorecard"]
```

### 3.3 End-to-End En-Route Disruption & Polyglot Recovery Flow

```mermaid
sequenceDiagram
    participant Driver as Driver UI / CarPlay
    participant Orch as EVNavigatorTripWorkflow (Go 1.27)
    participant Tel as CorridorTelemetryService (Go 1.27 Nexus)
    participant Com as CommercialConciergeService (Java 26 Nexus)
    participant PDP as Suite 7 Consent PDP (Java 26)
    participant Pln as RouteOptimizer Child WF (Go 1.27)

    Driver->>Orch: POST /v1/navigator/trips (Istanbul -> Bodrum, 90% SoC, max 13 TRY/kWh, min 150 kW, July Peak)
    par Concurrent Durable RPC Fan-Out (traceparent propagated)
        Orch->>Tel: query_corridor_readiness(M, A1..A4, PEAK)
        Tel-->>Orch: EVSE snapshots (LIVE/STALE), power-share, climate factor, ferry waits
    and
        Orch->>Com: evaluate_stops_and_policies(driverRef, candidateEvseUids, policy, tr/en/de/nl)
        Com->>PDP: evaluateGrant(driverRef, roaming.share)
        PDP-->>Com: PERMIT (consentDecisionRef)
        Com-->>Orch: Policy-filtered EVSEs, optimal channel, locked minor-unit TRY/EUR quotes
    end
    Orch->>Pln: OptimizeCorridorFamilies(filteredSites, vehicle, climateLoad)
    Pln-->>Orch: Ranked M + A1..A4 plans (drive + charge + queue, reserve >= 15%)
    Orch-->>Driver: Ranked plans + localized explanation (at least one alternative family)
    Driver->>Orch: Signal SelectPlan(family=M) -> ev.trip.trip-state-changed.v1 (ACTIVE)

    Note over Orch,Tel: Durable zero-CPU wait during corridor travel
    Tel->>Orch: Disruption event: Soke DC OUTOFORDER (or Oksijen queue = 22 min > 15 min peak)
    Orch->>Pln: ReplanFromCurrentPosition(km, currentSoC, updatedSites) [p95 <= 1 s]
    Pln-->>Orch: A3 Aydin detour saves 14 min (> 5 min threshold, CP-NAV-003)
    Orch->>Com: evaluate_stops_and_policies(a3EvseUid)
    Com-->>Orch: BILATERAL_OCPI eligible, 1140 kurus/kWh (within 1300 kurus policy)
    Orch-->>Driver: HITL Prompt (CarPlay-safe): "Soke offline. Detour via A3 saves 14 min at 11.40 TRY/kWh."
    Driver->>Orch: POST /v1/navigator/trips/{tripId}/decisions (APPROVE_DETOUR)
    Orch-->>Driver: Active plan updated + ev.trip.trip-state-changed.v1 emitted
```

### 3.4 Zero-Shared-Code Cross-Language Nexus Contracts

The complete machine-validated OpenAPI `3.1.0` / JSON Schema `2020-12` contract lives in [`docs/contracts/openapi/navigator-stage6b-rpc-v1.yaml`](../contracts/openapi/navigator-stage6b-rpc-v1.yaml) and is verified in CI by `tools/internal/contracts/navigator_stage6b_test.go`.

| Service / Endpoint | Caller → Handler Runtime | Target Queue | Operations | Core Wire Invariants |
|---|---|---|---|---|
| **Edge Trip API** | Client/Gateway → `EV_PNC_planner` (Go 1.27) | `ev-nav-orchestrator-tq` | `POST /v1/navigator/trips`, `GET /v1/navigator/trips/{tripId}`, `POST /v1/navigator/trips/{tripId}/decisions` | `Accept-Language` (`tr\|en\|de\|nl`), `X-Request-ID`, `traceparent`, `Idempotency-Key` on POST, RFC 9457 errors |
| **`CorridorTelemetryService`** (`corridor-telemetry`) | Go 1.27 → Go 1.27 (`EV_PNC_telemetry`) | `ev-telemetry-agent-tq` | `query_corridor_readiness`, `diagnose_site_disruption` | `15 min` `LIVE`/`STALE`/`UNKNOWN` freshness, `k1Verified` boolean, `LIVE`/`HISTORICAL` queue source, zero PII |
| **`CommercialConciergeService`** (`commercial-concierge`) | Go 1.27 → **Java 26 + Spring Boot 4.1.2** | `ev-commercial-concierge-tq` | `evaluate_stops_and_policies`, `orchestrate_session_fallback_or_guest_preauth` | Integer minor units (`TRY` kuruş / `EUR` cents), `marginBps <= 2000`, `RESALE_ADR_0006` / `AGENCY_TR01_OPTION_E`, `HUBJECT_OICP` / `BILATERAL_OCPI` / `AD_HOC_USER`, fail-closed consent, opaque `pspPaymentMethodToken` only |

### 3.5 Deterministic Core vs. AI Reasoning Guardrail Matrix

| Capability | Deterministic Domain Service (Source of Truth) | AI Agentic Step (Orchestration & UX) | Hard Safety Boundary |
|---|---|---|---|
| **Route & SoC Math** | `EV_PNC_planner` (`internal/dag.OptimizeCorridor`) | Parses natural-language preferences; explains trade-offs | AI **cannot** invent stop coordinates, alter SoC feasibility, or violate `reserveSoC >= 15%`. |
| **Freshness & K1 Evidence** | `EV_PNC_telemetry` (`internal/ingest`, `internal/epdk`) | Summarizes congestion/fault trends | Unverified `user_listed` stations always keep `k1Verified = false`. |
| **Consent Enforcement** | Suite 7 `EV_PnC_Consent_decision` | Explains denial or prompts re-consent | **Fail-closed:** unreachable PDP or revoked grant always halts roaming with `503`/`403`. |
| **Pricing & Margin Cap** | `EV_PNC_payments` (`pricing-api`, `CalculateResalePriceMinor`) | Presents `TRY`/`EUR` comparison vs physical POS | Integer minor units only; `> 2000 bps` margin rejected `422 ProblemDetails` unconditionally. |
| **Payment & Settlement** | `EV_PNC_payments` & `EV_PNC_invoicing` (PostgreSQL + Outbox) | Guides 3DS HITL & localized receipt delivery | Mandatory `Idempotency-Key`; single capture `0 <= final <= preAuth`; Redis Pub/Sub banned (`ADR-0022`). |
| **Adversarial Input Defense** | Schema validation + prompt-boundary sanitizer | Treats CPO descriptions as untrusted data | Prompt-injection strings in CPO metadata cannot override policy caps, consent, or DP constraints (`UC-NAV-16`). |

### 3.6 Concrete Stage 6b Cross-Language Wire Payload Walkthrough

Below is the exact pseudonymous JSON shape exchanged over Temporal Nexus (`commercial-concierge` → `ev-commercial-concierge-tq`) between Go 1.27 (`EV_PNC_planner`) and Java 26 + Spring Boot 4.1.2 (`CommercialConciergeService`), verified against [`navigator-stage6b-rpc-v1.yaml`](../contracts/openapi/navigator-stage6b-rpc-v1.yaml):

```json
// Request headers: Accept-Language: de | X-Request-ID: <uuid> | Idempotency-Key: idem-eval-a4-010
//                  traceparent: 00-11111111111111111111111111111111-2222222222222222-01
{
  "actorType": "GUEST",
  "guestSessionRef": "gst-a4-010",
  "consentGrantRef": "grt-roam-010",
  "candidateEvseUids": ["EVSE-A4-AVENUE-01", "EVSE-A4-MARINA-01"],
  "pricingModel": "RESALE_ADR_0006",
  "policy": {
    "maxPriceMinorPerKwh": 1300,
    "minPowerKw": 150,
    "blockOperators": ["OP-BLOCKED"],
    "preferPlugAndCharge": true
  }
}
```

```json
// Java 26 Response (200 OK, Content-Language: de, integer minor units, zero PII)
{
  "consentStatus": "PERMIT",
  "consentDecisionRef": "dec-s7-010",
  "evaluatedStops": [
    {
      "evseUid": "EVSE-A4-AVENUE-01",
      "eligible": true,
      "selectedChannel": "BILATERAL_OCPI",
      "pricingModel": "RESALE_ADR_0006",
      "merchantOfRecord": "EMSP",
      "pricePerKwhMinor": 739,
      "eurEquivalentMinor": 20,
      "directCardPricePerKwhMinor": 650,
      "currency": "TRY",
      "marginBps": 1200,
      "fxRateMicros": 36950000,
      "exceedsDirectCardBand": false,
      "physicalPosPresent": true,
      "pncSupported": true,
      "quoteId": "quote-a4-010"
    }
  ],
  "localizedBrief": "EVSE-A4-AVENUE-01 (400 kW DC) verfugbar uber Bilateral OCPI fur 7,39 TRY/kWh (ca. 0,20 EUR/kWh, inkl. MwSt., im 15%-Direktkartenband)."
}
```

---

## 4. Target Personas & Detailed Functional Requirements

### 4.1 Personas

| Persona | Profile | Channels & Languages | Core Success Criteria |
|---|---|---|---|
| **P-01 Domestic Corridor Driver** | Registered eMSP user driving `M` / `A3` (İstanbul ↔ Bodrum) | ISO 15118 PnC + bilateral OCPI + optional `L-02` loyalty (`tr`) | Zero Oksijen queue traps (`KPI-1`), policy cap enforced, automatic plug-in charging & GİB invoice. |
| **P-02 International Tourist Guest** | Foreign visitor driving `A2` / `A4` (Didim–Milas–Bodrum) | `AD_HOC_USER` (`whitelist = NEVER`), foreign Visa/Mastercard/Apple Pay/Google Pay (`en`/`de`/`nl`) | Zero Turkish phone/TCKN friction, locked `TRY`/`EUR` quote vs physical `>= 50 kW` POS (`K8`), same-screen PnC fallback, localized VAT receipt. |
| **P-03 Sparse-Corridor Explorer** | Driver taking `A1` Çanakkale via Gelibolu ferry or 1915 Bridge | Registered or Guest (`tr`/`en`) | Guaranteed `>= 15%` arrival reserve SoC (`CP-NAV-004`), transparent ferry vs bridge total-time ranking (`CP-NAV-005`). |
| **P-04 OEM-Connected / Manual-SoC Driver** | Tesla Fleet API (`EV_PNC_vehicle-gateway`) OR Togg/BYD manual/Android Auto (`ADR-0019`) | Official telemetry or guided manual SoC (`tr`/`en`) | Conservative SoC safety when manual reading ages; zero VIN/plate/GPS on Kafka (`ADR-0013`). |
| **P-05 Corridor Pilot Operations & Analytics Lead** | Internal analyst governing `EV_PNC_pilot-analytics` | Internal RBAC/OIDC dashboard & `--k1-cli` | Daily reproducible `K1`/`K1-H`, `K8`, and `KPI-1`–`KPI-7` split by `CONTROL`/`TREATMENT` and `normal`/`peak` with zero PII (`PrivacyGuard`). |

### 4.2 Functional Requirements Traceability Matrix (EARS)

| Req ID | Priority | EARS Requirement | Programme Trace | Gherkin Use Case(s) |
|---|---|---|---|---|
| **PRD-NAV-01** | `P0` | THE planner SHALL rank candidate routes across `M` and `A1`–`A4` by `total_time = drive + charge + expected_queue`, displaying each component separately and showing `>= 1` alternative family during peak periods. | `CP-GEO-001`, `CP-NAV-001`, `CP-PEAK-002`, `FR-06` | `UC-NAV-01` |
| **PRD-NAV-02** | `P0` | THE planner SHALL enforce deterministic policy filtering (`maxPriceMinorPerKwh`, `minPowerKw`, operator allow/block) in both candidate ranking and OCPI real-time authorization. | `FR-07`, RFP §3.2 | `UC-NAV-02` |
| **PRD-NAV-03** | `P0` | THE planner SHALL enforce configured arrival reserve SoC (`>= 15%` on sparse `A1`), reject nearer slower stops, and include crossing waits (Gelibolu ferry vs 1915 Çanakkale Bridge). | `CP-NAV-004`, `CP-NAV-005`, `ADR-0015` | `UC-NAV-03` |
| **PRD-NAV-04** | `P0` | THE planner SHALL compute charging time from vehicle charge curve, shared site power (`KPI-6`), arrival SoC, and summer climate-load correction on `A4`. | `CP-NAV-002` | `UC-NAV-04` |
| **PRD-NAV-05** | `P0` | WHILE a trip is `ACTIVE`, WHEN a planned stop faults (`OUTOFORDER`), queue exceeds `10` min (`15` min peak), or an alternative saves `> 5` min, `EVNavigatorTripWorkflow` SHALL re-plan within `p95 <= 1 s`, suspend durably on a HITL gate, and update or retain the plan per driver signal. | `CP-NAV-003`, `CP-IDLE-002`, `FR-13`, `NAV-24` | `UC-NAV-05`, `UC-NAV-06` |
| **PRD-ORCH-01** | `P0` | EVERY AI model call and specialist tool step across Go 1.27 and Java 26 workers SHALL execute as an individually checkpointed durable activity so mid-loop worker crashes resume with zero duplicate side effects (`Idempotency-Key`) and `409 Conflict` on mismatched key reuse. | `ADR-0024`, Demo 6b, `ADR-0011` | `UC-NAV-07`, `UC-NAV-08` |
| **PRD-COM-01** | `P0` | THE Java 26 `CommercialConciergeService` SHALL evaluate multi-channel EVSE access (`HUBJECT_OICP`, `BILATERAL_OCPI`, `AD_HOC_USER`), pick lowest guest price tie-broken by `< 15 min` live status, and operate seamlessly under Hubless Fallback Option E. | `CP-ACCESS-001..002`, `ADR-0005` | `UC-NAV-09` |
| **PRD-GUEST-01** | `P0` | THE guest pricing flow (`NAV-2` / `TR-07`) SHALL compute locked VAT-inclusive `TRY`/`EUR` minor-unit quotes (`ADR-0006`), reject `marginBps > 2000` (`422`), flag `K8 > +15%` spread, report `>= 50 kW` physical POS status, and support runtime toggle to `AGENCY_TR01_OPTION_E`. | `ADR-0006`, `CP-PRICE-001..003`, `TR-01`, `TR-07` | `UC-NAV-10`, `UC-NAV-11` |
| **PRD-PNC-01** | `P0` | THE platform SHALL expose only Registration and Customization menus (zero "Start Plug & Charge" button), log ISO 15118 attempt outcomes (`KPI-3`), fall back on the same screen on `pool not reachable` to `AD_HOC_USER` (`whitelist = NEVER`) with durable 3DS HITL, and release holds via compensation if `StartSession` fails. | `FR-01`, `CP-PNC-001..003`, `PAY-11` | `UC-NAV-12` |
| **PRD-CON-01** | `P0` | BEFORE any roaming authorization or token dispatch, `CommercialConciergeService` and `EV_PNC_ocpi-emsp` SHALL call Suite 7 `EV_PnC_Consent_decision` fail-closed (`503`/DENY on outage, revocation, or conflicting source) while preserving W3C `traceparent`. | `RC-GATE-001..004`, `ADR-0007`, `ADR-0022`, `VAL-06` | `UC-NAV-13` |
| **PRD-SET-01** | `P0` | UPON `85%` DC end-condition or charge stop, the workflow SHALL issue move-your-vehicle & occupancy-fee alerts (`CP-IDLE-003`), reconcile single-writer `CDR` into bounded payment capture, emit `L-02`-gated loyalty earn (`MPV_PAYMENT`), trigger dual-event GİB invoicing/localized receipt, and pass `PrivacyGuard` zero-PII checks. | `CP-IDLE-003`, `DP-1`, `V-01`, `RC-LOY-*`, `ADR-0013` | `UC-NAV-14` |
| **PRD-VEH-01** | `P0` | `EV_PNC_planner` SHALL ingest `OEM_STREAM` SoC via `ev.vehicle.soc-observed.v1` (`vehicleRef` only, zero VIN/plate) and conservatively decay stale `USER_ENTERED` / `HEAD_UNIT` readings (`ADR-0019`). | `ADR-0019`, `ADR-0013` | `UC-NAV-15` |
| **PRD-SEC-01** | `P0` | Adversarial prompt-injection content inside external CPO station metadata SHALL NEVER bypass deterministic policy caps, reserve SoC math, or fail-closed Consent PDP enforcement. | `ADR-0024` §3, OWASP LLM01 | `UC-NAV-16` |

---

## 5. Failure Mode & Effects Analysis (FMEA) & Guardrails

| Failure Mode | Trigger / Fault Injection (`EV_PNC_simulator`) | Detection Signal | Automated Resilience & Recovery Behavior |
|---|---|---|---|
| **Java 26 Concierge worker pod evicted mid-loop** | `SIGKILL` after Consent PDP & PSP hold, before narration | Durable engine activity heartbeat timeout | Surviving worker on `ev-commercial-concierge-tq` replays checkpointed steps; PostgreSQL `Idempotency-Key` blocks duplicate PSP hold (`UC-NAV-07`). |
| **Suite 7 Consent PDP unreachable / timeout** | Network partition or `503` on `EV_PnC_Consent_decision` | Circuit breaker + `p95 > 50 ms` alert | **Fail-closed:** immediate `503 ProblemDetails` denial; zero tokens/commands leave eMSP (`UC-NAV-13`, `ADR-0022`). |
| **Planned corridor stop faults en route** | CPO pushes `OUTOFORDER` via `ev.roaming.evse-status-changed.v1` | `EVNavigatorTripWorkflow` signal listener | Go DP re-plans in `< 2 ms`, verifies new stop via Java Concierge, suspends on HITL detour approval (`UC-NAV-05`). |
| **CPO `StartSession` fails after guest pre-auth** | `EV_PNC_simulator /_mock/rules` injects OCPI `500`/timeout | Activity failure after bounded retries | Durable compensation calls `EV_PNC_payments` `RELEASE_HOLD` atomically; driver receives localized retry/alternative guidance (`UC-NAV-12`). |
| **Poison-pill malformed Kafka event** | Schema mismatch / `DeserializationException` | Non-blocking retry exclusion (`ADR-0023`) | Routed immediately to `-dlt` topic + durable `dlt_records` table + alert; zero consumer lag stall. |
| **Türkiye Model Inference Gateway outage** | Inference endpoint `503` or latency `> 4 s` | Resilience4j time limiter & circuit breaker | Kill-switch degrades gracefully to deterministic template summaries (`tr`/`en`/`de`/`nl`) while Go DP (`POST /v1/plan`) and Java commercial services remain 100% online. |
| **Cross-language Nexus trace header stripped** | SDK version lacks native header propagation | Contract header assertion & OTel span audit | Explicit `traceparent` + `correlationId` carried in `navigator-stage6b-rpc-v1.yaml` payload/header envelope; span links reconstruct unified waterfall (`ADR-0022`/`0023`). |
| **Stage 6a & 6b demo workers run concurrently** | Shared queue names in one namespace | Worker startup lint + deployment runbook | `QUEUE_PREFIX` Twelve-Factor env var isolates queues per demo stage (`ADR-0024` §6). |

---

## 6. Non-Functional Requirements, Delivery Bar & Compliance

1. **Zero-Python Enterprise Stack (`ADR-0021`):** CI (`pnc-auditor --forbid-python=true`) fails any PR introducing `*.py`, `pyproject.toml`, `requirements*.txt`, or `uv.lock`. All runtime, contract validation, simulation, and tooling code uses **Go 1.27** and **Java 26 + Spring Boot 4.1.2** (zero Kotlin).
2. **Latency & Scale Budgets:** Single-family 500 km DP `< 2 s`; 5-family 500 km re-plan `p95 <= 1 s` (measured `0.36 ms` bench / `1.51 ms` `-race` in `NAV-24`); Consent PDP `p95 <= 50 ms`; Hubject authorize `<= 10 s` (`<= 0.5 s` internal); telemetry live window `<= 15 min`; cold agentic trip plan `<= 6 s` p95.
3. **Messaging & Storage Guardrails (`ADR-0022`, `ADR-0023`):** Tier-1 money/consent/billing/trip state uses PostgreSQL + transactional outbox → Strimzi 1.3.1 / Kafka 4.3.2 KRaft (`min.insync.replicas >= 2`, RF `>= 3`, `AckMode.MANUAL_IMMEDIATE`, atomic `INSERT ... ON CONFLICT DO NOTHING`). Redis Pub/Sub is strictly banned for state/money paths.
4. **Twelve-Factor, Dry-Run & Local Delivery Standard:** Config strictly from environment variables; unified Bearer JWT auth across UI and API with a local OIDC issuer; 100% offline local demo against `EV_PNC_simulator` under Docker Compose (`<= 8 GB` Mac memory cap checked via `mac_guard.sh`); Playwright + Gherkin UI journey tests green before any card claims `SHIPPED`.
5. **DevSecOps & Scale Testing:** `gitleaks` clean (project rules for TCKN, PAN, OCPI token, JAAS secrets); `COPUR/cvedetector` pre-push gate clean (zero unmitigated `CRITICAL`/`KEV`, zero `:latest` tags); Layer 1 per-endpoint I/O budget tests, Layer 2 nightly peak-corridor k6 load tests, and Layer 3 feature-flagged staged rollout (`CONTROL`/`TREATMENT`) with automatic rollback.

### 6.1 Local Docker Compose Resource Budget (`<= 8 GB` Cap) & Twelve-Factor Compliance

| Compose Service (Stage 6b Demo) | Runtime | `mem_limit` | `cpus` | Dry-Run / Healthcheck Contract |
|---|---|---|---|---|
| `temporal-dev` + UI | Pinned Temporal image | `768m` | `1.0` | `GET /health` + Nexus endpoints registered |
| `postgres` + `valkey` | Pinned Postgres 17 + Valkey 8 | `768m` | `1.0` | `pg_isready` / `valkey-cli ping` |
| `kafka-kraft` (single-node dev) | Pinned Kafka 4.3.2 | `1024m` | `1.0` | `kafka-topics --list` (22 pre-created topics) |
| `ev-pnc-simulator` + Tool Server | Go 1.27 distroless | `256m` | `0.5` | `--hubject`, `--gireve`, `--cpo`, `/_mock/rules` |
| `ev-pnc-planner` (`plannerd` + `navigator-worker`) | Go 1.27 distroless | `384m` | `0.5` | `GET /healthz`, `GET /readyz`, `ev-nav-orchestrator-tq` |
| `ev-pnc-telemetry` (`telemetryd` + worker) | Go 1.27 distroless | `256m` | `0.5` | `GET /healthz`, `ev-telemetry-agent-tq` |
| `ev-commercial-concierge` (Java 26 + Boot 4.1.2) | Eclipse Temurin 26 JRE pinned | `1024m` | `1.0` | `/actuator/health/readiness`, `ev-commercial-concierge-tq` |
| `local-oidc` + `navigator-demo-ui` | Pinned OIDC + Nginx/TS | `384m` | `0.5` | Local Bearer JWT issuer + Playwright UI target |
| **Total Peak Budget** | — | **`4.86 GB`** | **`6.0`** | Safely below `8 GB` Docker Desktop ceiling (`mac_guard.sh`) |

All services enforce the Twelve-Factor contract: single tracked codebase per repo, pinned dependencies, 100% env-var config (`ORCHESTRATOR_ADDR`, `MODEL_GATEWAY_URL`, `QUEUE_PREFIX`, `PRICING_MODE`, `OIDC_ISSUER_URI`), stateless workers, stdout JSON logs with `traceparent`, graceful `SIGTERM` shutdown, and one-off Flyway migration / endpoint-registration containers.

---

## 7. Verbose Use-Case Catalogue (16 Executable Gherkin Scenarios)

All 16 verbose, BRIEF-compliant use cases live in [`docs/pilot/acceptance/ev-navigator-polyglot-orchestration.feature`](../pilot/acceptance/ev-navigator-polyglot-orchestration.feature) and are statically verified on every CI run by `tools/internal/contracts/navigator_stage6b_test.go`:

| UC ID | Rule Domain | Scenarios & Edge Cases Verified | Tags |
|---|---|---|---|
| **UC-NAV-01** | Corridor Optimization | İstanbul → Bodrum July peak fan-out across Go & Java 26; drive/charge/queue split; `>= 1` alternative family (`M` + `A3`) | `@P0 @happy @CP-GEO-001 @CP-NAV-001 @CP-PEAK-002` |
| **UC-NAV-02** | Policy Filtering | Max `13.00 TRY/kWh`, min `150 kW`, operator blocklist enforced in both DP ranking and OCPI token authorize | `@P0 @boundary @FR-07` |
| **UC-NAV-03** | Sparse Corridor & Crossing | `A1` Çanakkale `>= 15%` reserve SoC; rejects nearer slower stop; compares `50 min` Gelibolu ferry vs 1915 Bridge | `@P0 @boundary @CP-NAV-004 @CP-NAV-005` |
| **UC-NAV-04** | Physics & Derating | `A4` Bodrum July summer climate-load correction + `2`-vehicle power-sharing derating (`KPI-6`) | `@P0 @happy @CP-NAV-002 @CP-IDLE-004` |
| **UC-NAV-05** | En-Route HITL Detour | Söke `OUTOFORDER` outage triggers `< 1 s` Go re-plan, durable HITL pause, CarPlay summary, and `A3` detour approval | `@P0 @resilience @hitl @CP-NAV-003` |
| **UC-NAV-06** | HITL Declined Detour | Oksijen `22 min` peak queue offers `A3` detour; driver declines → original route retained, `KPI-4` offer/decline logged | `@P1 @boundary @hitl @CP-IDLE-002` |
| **UC-NAV-07** | Polyglot Crash Recovery | Java 26 `ev-commercial-concierge-tq` worker killed mid-loop after Consent PDP + PSP hold; replay finishes with `1` hold (`Idempotency-Key`) | `@P0 @resilience @idempotency @ADR-0024` |
| **UC-NAV-08** | Idempotency Conflict | Reusing `Idempotency-Key` with altered `evseUid`/quote returns `409 Conflict` (`ProblemDetails`) with zero side effects | `@P0 @error @idempotency @ADR-0011` |
| **UC-NAV-09** | Multi-Channel & Option E | Chooses cheapest channel (`BILATERAL_OCPI` over `HUBJECT_OICP`), tie-broken by `< 15 min` live status; survives hub outage | `@P0 @happy @resilience @CP-ACCESS-001 @CP-ACCESS-002` |
| **UC-NAV-10** | Tourist Guest Quote (`TR-07`) | `Accept-Language: de` on `A4` Bodrum; locked `ADR-0006` `TRY`/`EUR` minor-unit quote; `>= 50 kW` POS compare; `> 20%` margin rejected `422` | `@P0 @happy @error @CP-PRICE-001 @CP-PRICE-002 @NAV-2` |
| **UC-NAV-11** | `TR-01` Agency Toggle | Runtime `pricing.mode = AGENCY_TR01_OPTION_E` flips `merchantOfRecord = CPO` + `agencyCommissionBps = 650` cleanly | `@P0 @compliance @TR-01 @NAV-2` |
| **UC-NAV-12** | PnC Fallback & Compensation | ISO 15118 `pool not reachable` falls back on same screen in German to `AD_HOC_USER` (`whitelist = NEVER`), handles 3DS HITL, and releases hold on `StartSession` failure | `@P0 @error @compensation @CP-PNC-002` |
| **UC-NAV-13** | Fail-Closed Consent PDP | Revoked grant, conflicting MCS/app grants, or Suite 7 PDP outage returns `503`/`403` with correlated W3C `traceparent` | `@P0 @error @compliance @RC-GATE-001 @ADR-0022` |
| **UC-NAV-14** | Idle Alert, Settlement & Privacy | `85%` DC move-vehicle alert (`CP-IDLE-003`), single-writer CDR bounded capture, `L-02` loyalty `MPV_PAYMENT`, dual-event GİB receipt, `PrivacyGuard` zero-PII | `@P0 @happy @compliance @CP-IDLE-003 @ADR-0013` |
| **UC-NAV-15** | Vehicle SoC Provenance | `OEM_STREAM` (`vehicleRef` only) vs stale `USER_ENTERED` (`1800 s` old) applying conservative arrival reserve buffer | `@P1 @boundary @compliance @ADR-0019` |
| **UC-NAV-16** | Prompt-Injection Defense | Adversarial text inside untrusted CPO location notes fails to override `13.00 TRY/kWh` cap, reserve SoC, or Consent PDP | `@P0 @error @compliance @security` |

---

## 8. Pilot KPIs, Go/No-Go Integration & Phased Rollout

### 8.1 Operational KPIs (`docs/pilot/kpis.md`) & Agentic Health Targets

| Metric | Pilot Target | Source / Enforcement |
|---|---|---|
| `KPI-1` Mean charger wait (`75 m` arrival → charge start) | `<= 8 min` normal · `<= 15 min` peak | `ev.trip.arrival-observed.v1` + OCPI Session (`EV_PNC_pilot-analytics`) |
| `KPI-2` Planned vs. actual total trip duration variance | `<= 12%` | `EV_PNC_planner` + trip telemetry |
| `KPI-3` Plug & Charge start success rate | `>= 85%` pilot · `>= 95%` prod | OCPI Session + PNCP/OPCP (gated on `K2`/`K3`) |
| `KPI-4` Peak alternative corridor adoption rate | `>= 20%` | `EVNavigatorTripWorkflow` HITL detour acceptance |
| `KPI-5` Guest `AD_HOC_USER` conversion rate | `>= 40%` | `EV_PNC_payments` + `EV_PNC_ocpi-emsp` |
| `KPI-6` Power-sharing degradation impact | `<= 25%` mean drop | `EV_PNC_telemetry` simultaneous-session history |
| `KPI-7` Live charger data coverage (`<= 15 min`) | `>= 70%` | `EV_PNC_telemetry` freshness classifier |
| **Stage 6b Crash-Recovery Integrity** | `100%` zero duplicate holds/charges | Chaos drill (`UC-NAV-07`) + `Idempotency-Key` audit |
| **Cross-Boundary Trace Correlation** | `>= 99%` linked Go ↔ Java spans | OTel `traceparent` verification (`ADR-0022`/`0023`) |

### 8.2 Phased Implementation Roadmap

1. **Phase 0 (Foundation Stabilization):** Merge open walking-skeleton PRs (`NAV-22`, `NAV-24`, `INV-1`, `INV-2`); publish `EV_PNC_ocpi-model` `Money`/`EventTime` + Avro schemas (`M-01`, `X-03`); land `PLT-76` ASP catalog pilot.
2. **Phase 1 (Stage 6b Local Polyglot Demo):** Implement `internal/workflow` + `cmd/navigator-worker` in `EV_PNC_planner` (Go 1.27), wire `CorridorTelemetryService` (`EV_PNC_telemetry`, Go 1.27) and `CommercialConciergeService` (Java 26 + Spring Boot 4.1.2 + Spring AI) against `EV_PNC_simulator` under Docker Compose (`<= 8 GB` cap), and pass all 16 Gherkin + Playwright UI journeys.
3. **Phase 2 (Live Persistence, HITL & A2/A4 Guest Flow):** Cut over PostgreSQL/TimescaleDB/PostGIS + Kafka KRaft outbox relays (`PLN-02`, `TEL-06`, `PAY-11`, `PAY-4`, `ANA-06`), load `v1` routed corridor geometries (`TEL-07`), and ship React Native + thin CarPlay/Android Auto modules.
4. **Phase 3 (Corridor Pilot & EU Readiness):** Deploy dual-region Türkiye K8s (`tr-istanbul-1` + `tr-ankara-1`, `ADR-0020`), run 4-week baseline + `50%` `CONTROL`/`TREATMENT` pilot trips on `M` and `>= 3` alternative families (`CP-GEO-003`), activate `EV_PNC_vehicle-gateway` (`ADR-0019`), and onboard European OCPI 2.3.0 / Hubject / GIREVE hubs conditional on `K1`–`K9` (with Fallback Option E guaranteeing uninterrupted pilot continuity).
