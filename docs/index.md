# EV_PNC documentation

Source of truth for the EV_PNC platform: a neutral eMSP integration layer for Turkey-first, Europe-ready Plug&Charge, navigation and payments.

> Plug in, charging starts, payment completes in the background.

| Section | What is in it |
|---|---|
| [Purpose](purpose.md) | Project purpose (AMAC), 24 Oct 2026, in Turkish |
| [EV Navigator PRD](prd/ev-navigator-route-planner-prd.md) | Homogeneous PRD, FMEA, Stage 6b Go 1.27 / Java 26 polyglot orchestration (`ADR-0024`), [OpenAPI/RPC contract](contracts/openapi/navigator-stage6b-rpc-v1.yaml), and 16 Gherkin use cases |
| [RFP v2.1](rfp/rfp-v2.md) | The RFP with the four OCPI corrections, and [what changed](rfp/CHANGES.md) |
| [Architecture decisions](adr/index.md) | ADR-0001 to 0026 (`ADR-0012 rev 0.5` / `ADR-0021` Zero-Python Java 26 + Boot 4.1.2 & Go 1.27; `ADR-0020` Türkiye dual-region K8s; `ADR-0022/0023` Redis/Kafka resilience; `ADR-0024` EV Navigator orchestration); next number is 0027; ADR-0025 reserved by an open change; ADR-0026 sets Java 25 for context services |
| [Context repository checklist](templates/context-repo-checklist.md) | Repository template for the EV PnC context standard ([ADR-0026](adr/0026-context-per-repository-standard.md)) |
| [Kafka backend & event catalogue](architecture/kafka-backend/README.md) | 26 principles, tech stack, ADRs `0008`–`0015`, 22-topic `BACKWARD_TRANSITIVE` catalogue |
| [API versioning & sunset policy](architecture/api-versioning-and-sunset-policy.md) | `/v1/` URI versioning, RFC 8594 `Deprecation`/`Sunset`/`Link` headers, RFC 9457 errors |
| [Corridor pilot](pilot/index.md) | Scope, KPIs, requirements, acceptance features, tasks, go/no-go criteria (Turkish) |
| [Compliance (TR-03)](compliance/tr-03-provider-id-and-emaid-prefix.md) | TR country code, OCPI party ID, OICP ProviderID, EMAID prefix spec and Gate K5 evidence register |
| [Truth reports](truth-report/index.md) | Weekly one-page status per gate criterion |
| [Legal & compliance (P0-04)](compliance/p0-04-counsel-package-register.md) | Consolidated counsel package scope manifest (`Law 6493`, `TR-01/02/04/05/06/23`), Gate K4 dependencies, and single-dispatch evidence register |
| [Archive](archive/index.md) | Earlier RFP drafts, superseded |

## Architecture Diagrams

### 9-Pillar Synchronous & Asynchronous Blueprint

![9-Pillar Sync & Async Blueprint](architecture/diagrams/nine-pillar-sync-async-blueprint.svg)

Source: [nine-pillar-sync-async-blueprint.puml](architecture/diagrams/nine-pillar-sync-async-blueprint.puml)

### EV_PNC Platform & Consent Ecosystem — C4 Landscape

![EV_PNC Platform & Consent Ecosystem C4 Landscape](architecture/diagrams/platform-c4-landscape.svg)

Source: [platform-c4-landscape.puml](architecture/diagrams/platform-c4-landscape.puml)

### PnC Real-Time Authorize with Fail-Closed Consent Gate

![PnC Real-Time Authorize Sequence](architecture/diagrams/pnc-roaming-authorize-sequence.svg)

Source: [pnc-roaming-authorize-sequence.puml](architecture/diagrams/pnc-roaming-authorize-sequence.puml)

## Conventions

- Claims are labelled **F** (sourced fact), **K** (product owner's input, to verify), **I** (inference), **U** (unknown).
- Other repos link here instead of copying: hub specs live in EV_PNC_hub-contracts, consent documents in EV_PnC_Consent_docs.
- Not published here on purpose: negotiation material, e-mail drafts, legal question sets and the K6 ceiling. They stay in the product owner's private files.
