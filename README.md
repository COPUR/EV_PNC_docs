# EV_PNC_docs

Canonical programme documentation, Architecture Decision Records (`0001`–`0023`), corridor-pilot specs, event/packaging catalogues, and Go 1.27 validators for the neutral EV Plug&Charge and eMSP platform.

## 1. Point of View and value pitch

- **Point of view:** EV_PNC is a neutral eMSP integration and orchestration layer — neither a Charge Point Operator (CPO) nor a licensed payment institution — built Türkiye-first and Europe-ready so EV drivers plug in, charge, and pay seamlessly without managing fragmented CPO apps or roaming contracts.
- **Business value:** Enables the EV PnC tribe, commercial partners, and legal/regulatory reviewers to govern the İstanbul–Bodrum corridor pilot (`M` and `A1`–`A4`), roaming-hub Go/No-Go gates (`K1`–`K9`), and Türkiye-resident compliance (`KVKK Law No. 6698`, `EPDK` / `Şarj Hizmeti Yönetmeliği`, `GİB`, `TR-01..TR-18`) from one single-source specification before committing capital or signing hub contracts.
- **Product value:** Gives every downstream engineering squad (`ROA`, `TEL`, `CON`, `PAY`, `INV`, `NAV`, `PLT`, `SEC`) deterministic contracts, ADRs, component dependency graphs, topic catalogues, and CI validators so independent services interoperate without distributed-monolith coupling or dual-truth drift.

## 2. Exposed services and contracts

The table below reflects the repository manifest state. CI fails if it drifts once manifest automation (`PLT-71` / `PLT-75`) is enabled after the `PLT-76` two-repo pilot.

| Service | Interface (REST / event / MCP) | Version | Exposure (public / partner / internal) | Spec (Swagger / OpenAPI / AsyncAPI / MCP) | ASP catalog |
|---|---|---|---|---|---|
| none — documentation / tooling / infrastructure only | — | — | — | — | gated on `PLT-76` pilot |

> **Temporary contract staging note:** Until `EV_PNC_api-gateway` and `EV_PNC_pricing`/`EV_PNC_policy-engine` are provisioned in Wave 2, this repository stages the `NAV-2` (`TR-07`) guest-flow OpenAPI `3.1.0` contract at [docs/contracts/openapi/guest-flow-v1.yaml](docs/contracts/openapi/guest-flow-v1.yaml) with Go `1.27` contract tests in `tools/internal/contracts/`.

## 3. ASP registration (Api-Souq-Plus)

- **Manifest:** none yet — manifest filename (`api-manifest.yaml` / `.api-manifest.yaml`) and schema are governed by `PLT-70` and the `PLT-76` two-repo pilot.
- **Last registered:** not yet registered — ASP catalog integration and automated README badge updates are gated on the `PLT-76` pilot (`EV_PnC_Consent_contracts` + one runtime service); bulk pushes across 81 repositories are prohibited.
- **How it stays current:** Once `PLT-76` lands, a GitHub App scoped exclusively to the `COPUR/Api-Souq-Plus` registry repository (no cross-repo write PATs) will open or update a per-repo shard PR on every push to `main` and every release tag. Re-import is idempotent (unchanged SHA/specs produce no diff), OpenAPI `3.x` is normalized to `3.1`, Swagger `2.0` is converted to `3.1` prior to diffing, and this badge/version line will be updated automatically rather than by hand.

## 4. Architecture Vision (BDAT)

- **Vision last reviewed:** `2026-12-04 Europe/Istanbul` — Drafted by `application-architect` (`PLT-86`); pending layer-owner reviews — Business: `business-architect`; Data: `data-architect`; Application: `application-architect`; Technology: `technology-architect`; Pipeline: `cicd-devsecops`. Next review due `2027-06-02` (180-day target-4 cadence; 90-day recertification applies to target-5 domains).
- **ADRs and diagrams:** [ADR Index (`0001`–`0006`, `0020`–`0023`)](docs/adr/index.md), [Kafka Backend ADRs (`0008`–`0015`)](docs/architecture/kafka-backend/README.md), and [Vehicle Integration ADR (`0019`)](docs/architecture/vehicle-integration/adr/0019-vehicle-integration-and-digital-key.md).

### 9-Pillar Synchronous & Asynchronous Blueprint

![9-Pillar Sync & Async Blueprint](docs/architecture/diagrams/nine-pillar-sync-async-blueprint.svg)

Source: [nine-pillar-sync-async-blueprint.puml](docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml) · Policy: [API Versioning & Sunset Policy (RFC 8594)](docs/architecture/api-versioning-and-sunset-policy.md)

### EV_PNC Platform & Consent Ecosystem — C4 Landscape

![EV_PNC Platform & Consent Ecosystem C4 Landscape](docs/architecture/diagrams/platform-c4-landscape.svg)

Source: [platform-c4-landscape.puml](docs/architecture/diagrams/platform-c4-landscape.puml)

### PnC Real-Time Authorize with Fail-Closed Consent Gate

![PnC Real-Time Authorize Sequence](docs/architecture/diagrams/pnc-roaming-authorize-sequence.svg)

Source: [pnc-roaming-authorize-sequence.puml](docs/architecture/diagrams/pnc-roaming-authorize-sequence.puml)

### 4.1 Business (owner: business-architect)

- **Current state:** Defines programme vision ([purpose](docs/purpose.md)), RFP v2.1 ([rfp-v2](docs/rfp/rfp-v2.md)), the İstanbul–Bodrum corridor pilot (`M` + `A1`–`A4` in [scope](docs/pilot/scope.md), 32 EARS requirements in [spec](docs/pilot/spec.md), 7 Gherkin feature suites, 7 operational KPIs in [kpis](docs/pilot/kpis.md)), Go/No-Go decision rules `K1`–`K9` ([go-no-go](docs/pilot/go-no-go.md)), and weekly truth reports ([2026-12-04](docs/truth-report/2026-12-04.md)). Also temporarily hosts programme-level specs for `Policy engine`, `Pricing` ([ADR-0006](docs/adr/0006-guest-pricing.md)), `Plug & Charge` ([ADR-0003](docs/adr/0003-plugcharge-port.md)), and `NAV-2` guest flow ([A2/A4 comparison](docs/pilot/guest-flow-a2-a4.md)) where dedicated Wave 2 repos do not yet exist.
- **Target vision:** Reach depth `4` for platform/programme documentation (`EV_PNC_docs`) and depth `5` for core commercial/access capabilities (`Plug & Charge`, `Policy engine`, `Pricing`, `Access orchestration`) with verified legal, regulatory, and commercial gate evidence before hub contract signature.
- **Gaps:** `K4` (legal opinion on `TR-01`/`TR-05`), `K5` (`TR-03` provider ID / EMAID confirmation), and `K1`–`K3`/`K6`–`K8` remain `RED` or `UNKNOWN` ahead of the `2026-12-07` gate ([2026-12-04 truth report](docs/truth-report/2026-12-04.md)); `Access orchestration`, `Policy engine`, and `Pricing` still require bounded-context domain briefs, personas, and explicit repo ownership (`NAV-25`, `PAY-16`, `PLT-86`).

### 4.2 Data (owner: data-architect)

- **Current state:** Enforces Data Principles `DP-1..DP-8` ([01-principles](docs/architecture/kafka-backend/01-principles.md)), single-writer ownership across the 22-topic Kafka catalogue ([topics.csv](docs/architecture/kafka-backend/tools/topics.csv)) checked strictly by `eventflow-check`, `BACKWARD_TRANSITIVE` Avro schemas in Apicurio ([ADR-0010](docs/architecture/kafka-backend/adr/0010-event-contracts-and-topic-conventions.md)), pseudonymous-only log/event keys (`driverRef`/`vehicleRef` per [ADR-0013](docs/architecture/kafka-backend/adr/0013-personal-data-on-the-log.md)), minor-unit integer money + UTC `EventTime` (`DP-8`), 90-day H3 resolution-8 location trace minimization (`CP-KPI-004`), and `TR-03` EMAID evidence tracking ([tr-03-evidence.csv](docs/compliance/tr-03-evidence.csv)).
- **Target vision:** Automated Apicurio schema-compatibility gates on all event producers (`X-03`), verified KVKK Art. 7 erasure tombstone/compaction drills (`X-09`), and complete lineage parity between `topics.csv`, service outboxes, and `components.csv`.
- **Gaps:** Root [packaging/components.csv](packaging/components.csv) (33 components) lags [components_v2_1.csv](docs/architecture/kafka-backend/tools/components_v2_1.csv) (37 components, adding `loyalty-*` and `invoicing-*`); `X-03` Apicurio compatibility spike and `X-09` erasure drill remain open.

### 4.3 Application (owner: application-architect)

- **Current state:** Defines Application Principles `AP-1..AP-9` ([01-principles](docs/architecture/kafka-backend/01-principles.md)), bounded-context relationship map & aggregate ownership ([02-tech-stack](docs/architecture/kafka-backend/02-tech-stack.md)), component packaging metrics (`REP`/`CCP`/`CRP`/`ADP`/`SDP`/`SAP`) validated by `packaging-check`, API versioning/sunset/RFC 9457 error policy ([api-versioning-and-sunset-policy](docs/architecture/api-versioning-and-sunset-policy.md)), and the staged `NAV-2` guest-flow OpenAPI `3.1.0` contract ([guest-flow-v1.yaml](docs/contracts/openapi/guest-flow-v1.yaml)).
- **Target vision:** Strict API-first delivery across all Wave 1–3 services (`OpenAPI 3.1.0`, `AsyncAPI 3.0.0`, `Avro 1.12.0`), unified `components.csv` governance, and staged Wave 2–3 onboarding (`EV_PNC_api-gateway`, `EV_PNC_mobile`, `EV_PNC_pricing`, `EV_PNC_policy-engine`, `EV_PNC_plugcharge`) without premature repo sprawl.
- **Gaps:** Synchronize root [packaging/components.csv](packaging/components.csv) with `components_v2_1.csv`; hand off `NAV-2` guest-flow contract to `C-12` / `P2-04` once Wave 2 edge/pricing repos land; complete `PLT-76` ASP pilot before enabling automated manifest/portal sync (`PLT-71`/`PLT-75`).

### 4.4 Technology (owner: technology-architect; cicd-devsecops for the pipeline)

- **Current state:** Standardized on Go `1.27` (`tools/go.mod`) for documentation, packaging, eventflow, guest-contract, and `TR-03` provider-ID validators; platform architecture targets Java `26` + Spring Boot `4.1.2` + Go `1.27` + React Native with zero Python and zero Kotlin ([ADR-0012 rev 0.5](docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md), [ADR-0021](docs/adr/0021-zero-python-enterprise-stack-guardrail.md)), Türkiye dual-region Managed Kubernetes `tr-istanbul-1` + `tr-ankara-1` ([ADR-0020](docs/adr/0020-turkiye-dual-region-managed-k8s-hosting.md)), Redis Streams/OTel tracing ([ADR-0022](docs/adr/0022-redis-caching-pubsub-streams-tracing-resilience-guardrail.md)), and Strimzi `1.3.1` + Kafka `4.3.2` KRaft ([ADR-0023](docs/adr/0023-kafka-strimzi-kraft-consumer-resilience-and-tracing-guardrail.md)). CI gates run `docs / validate` (`.github/workflows/docs.yml`), `audit / gitleaks` + `forbid-python: true` + `ci-approver` pinned to `EV_PNC_infra-modules@f00e29f8`, and `review / verdict` pinned to `36e19a31` (`req-id-pattern: ""`).
- **Target vision:** Uniform SHA-pinned CI/CD workflows, `COPUR/cvedetector` DevSecOps gates, verified Strimzi KRaft failover drills (`X-02`), and automated ASP contract diffing (`PLT-71`/`PLT-75`) without `ci-approver` gate deadlocks.
- **Gaps:** [mkdocs.yml](mkdocs.yml) (`material`, `9.7.7` in docs CI history) still contains a `!!python/name:pymdownx.superfences.fence_code_format` fence directive for static docs rendering; `X-02` Strimzi failure drill, `tr-istanbul-1`/`tr-ankara-1` live provider bindings, and `PLT-76` ASP CI integration remain open.

## 5. Domain position, rules, KPIs and compliance

- **Domain position:** `Platform / Programme Documentation & Architecture Governance` (`EV_PNC_docs`), plus temporary documentation host for unprovisioned `Policy engine`, `Pricing`, and `Guest edge-api` contracts. Neighbours: `EV_PnC_Consent_docs` & `EV_PnC_Consent_contracts` (Customer-Supplier / Published Language), `EV_PNC_ocpi-model` & `EV_PNC_hub-contracts` (Published Language / shared-kernel contract pins), `EV_PNC_infra-modules` (reusable CI/Helm/Terraform guardrails), and Wave 1–2 runtime repos (`EV_PNC_ocpi-emsp`, `EV_PNC_hub-gateway`, `EV_PNC_telemetry`, `EV_PNC_pilot-analytics`, `EV_PNC_payments`, `EV_PNC_invoicing`, `EV_PNC_loyalty`, `EV_PNC_planner`).
- **Key business rules:**
  - `CP-ACCESS-001..002` ([spec](docs/pilot/spec.md)): Three-channel selection order (`Hubject`, bilateral `OCPI 2.2.1`, guest `AD_HOC_USER`), preferring lowest guest price and live status.
  - `CP-PRICE-001..002` / `ADR-0006` ([ADR-0006](docs/adr/0006-guest-pricing.md)): `guest_price_TL_kWh = (B2B_energy_TL_kWh + non_energy_TL / ref_kWh) × (1 + margin) × (1 + VAT)` in TL/kWh only, fixed per session, margin cap `<= 20%` until `TR-06`, agency fallback Option E if `TR-01` forbids resale.
  - `TR-03` / `K5` ([tr-03-provider-id-and-emaid-prefix](docs/compliance/tr-03-provider-id-and-emaid-prefix.md)): Blocking Türkiye provider ID and EMAID prefix verification prior to any hub contract signature.
  - `DP-1..DP-8`, `AP-1..AP-9`, `TP-1..TP-9` ([01-principles](docs/architecture/kafka-backend/01-principles.md)): Single-writer topics, no PII on logs/Kafka, minor-unit money, fail-closed consent & payment paths, and zero-Python backend/CI stack (`ADR-0021`).
- **KPIs:** Operational corridor targets `KPI-1` through `KPI-7` ([docs/pilot/kpis.md](docs/pilot/kpis.md) — e.g. wait time `<= 8 min` / peak `<= 15 min`, PnC success `>= 85%`, guest conversion `KPI-5 >= 40%`, live data coverage `KPI-7 >= 70%`) and Go/No-Go gate criteria `K1`–`K9` ([docs/pilot/go-no-go.md](docs/pilot/go-no-go.md)).
- **Regulatory notes:** `KVKK Law No. 6698` & `RC-NFR-002` (Türkiye data residency per `ADR-0020`, cross-border safeguards under `EV_PnC_Consent_*`), `EPDK` / `Şarj Hizmeti Yönetmeliği` (`2026-03-23` amendment on TL/kWh transparency & 85% DC end-condition notifications), and `GİB` e-Arşiv / `PCI` isolation. Legal-sensitive open questions (`TR-01..TR-07`) await formal Counsel / Security sign-off; no regulatory claims are invented here.
- **Requirements & documentation map:**
  - [docs/index.md](docs/index.md) — Documentation hub & MkDocs entry ([mkdocs.yml](mkdocs.yml))
  - [docs/purpose.md](docs/purpose.md) — Project purpose (`2026-10-24`, Turkish)
  - [docs/rfp/rfp-v2.md](docs/rfp/rfp-v2.md) & [docs/rfp/CHANGES.md](docs/rfp/CHANGES.md) — RFP v2.1 & OCPI corrections
  - [docs/adr/index.md](docs/adr/index.md) — Platform ADRs (`0001`–`0006`, `0020`–`0023`)
  - [docs/architecture/kafka-backend/README.md](docs/architecture/kafka-backend/README.md) — Kafka backend architecture, principles, tech stack, ADRs `0008`–`0015`
  - [docs/architecture/api-versioning-and-sunset-policy.md](docs/architecture/api-versioning-and-sunset-policy.md) — `/v1/` versioning, RFC 8594 Sunset, RFC 9457 Problem Details
  - [docs/pilot/index.md](docs/pilot/index.md) & [docs/pilot/traceability.csv](docs/pilot/traceability.csv) — Corridor pilot requirements & traceability (`CP-*`)
  - [docs/truth-report/index.md](docs/truth-report/index.md) — Weekly Go/No-Go truth reports
  - [BACKLOG.md](BACKLOG.md) & Kaneo `PLT-86` — Programme backlog and PoV/BDAT rollout
- **Business-depth rating:** `4` (Target `4` for Platform / Programme Docs; `5` required for Plug & Charge / Policy / Pricing domain coverage) — last reviewed `2026-12-04 Europe/Istanbul` by `application-architect` (`PLT-86`, pending `business-architect` narrative approval and layer-owner BDAT sign-offs). Next pass due `2027-06-02` (or on `PLT-76` pilot / `2026-12-07` gate update).

## Ownership

- **Owning squad:** PLT Platform (`platform-agent`, Kaneo board `PLT`)
- **CI & merge policy:** Changes land via pull request only. Every pull request runs Go validation (`docs / validate`), secret & hygiene scanning (`audit / gitleaks`, `audit / repository audit`), automated review (`review / verdict`), and the merge gate (`approve / ci-approver`). See [docs/ci-gates.md](docs/ci-gates.md).
- **Release & delivery metrics:** Only `cicd-agent` merges to protected `main`; lead time and deployment frequency are recorded from the first merge.

## How to run

Prerequisites: Go 1.27+ (Zero-Python stack per `ADR-0021`).

Run the documentation catalogue validators locally from the repository root:

```bash
(cd tools && go run ./cmd/eventflow-check ../docs/architecture/kafka-backend/tools/topics.csv --strict)
(cd tools && go run ./cmd/packaging-check ../docs/architecture/kafka-backend/tools/components_v2_1.csv --strict)
(cd tools && go run ./cmd/providerid-check ../docs/compliance/tr-03-evidence.csv --strict)
```

Browse programme documentation under `docs/` starting from [docs/index.md](docs/index.md) (navigation structure in [mkdocs.yml](mkdocs.yml)).

## How to test

Run static analysis (`go vet`), unit tests, and the end-to-end walking skeleton smoke test (`TestWalkingSkeletonSmoke`) with the race detector enabled:

```bash
(cd tools && go vet ./... && go test -race -v ./...)
```

Run only the end-to-end walking skeleton smoke test:

```bash
(cd tools && go test -race -v -run TestWalkingSkeletonSmoke .)
```

Apache-2.0.
