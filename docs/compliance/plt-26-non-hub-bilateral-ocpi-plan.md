# PLT-26: Non-Hub Bilateral OCPI Plan (Turkish Roaming Corridor)

- **Card:** `PLT-26` (Epic E2: Roaming hubs: Hubject and GIREVE | Iteration I2 | Points 3 | Owner: BizDev agent)
- **Traceability:** `UC-PLT-29` / `PLT-FS-09` / `PLT-F35`
- **Gherkin:** `docs/pilot/acceptance/plt/35_non_hub_bilateral_ocpi_plan.feature`
- **WorkflowIdPattern:** `/plt/non-hub-bilateral-ocpi/corridor-pilot-readiness/mvp-1/bilateral-ocpi-plan/v01/publish-bilateral-plan`
- **Machine-readable register:** `docs/compliance/plt-26-non-hub-bilateral-ocpi.csv`

## 1. Turkish Roaming Platforms Map

| Platform | Scope & Role | Protocol / Integration | EPDK Alignment |
| --- | --- | --- | --- |
| **Ortak Dolaşım Platformu** | National Turkish multi-CPO roaming layer for highway and urban charging networks | OCPI 2.2.1 bilateral/hub peering | Aligns with EPDK Charging Service Regulation interoperability and Şarj@TR price/availability reporting |
| **Ortak Şarj Platformu** | Domestic eMSP/CPO aggregation and shared roaming access across licensed Turkish operators | OCPI 2.2.1 + partner APIs | Supports EPDK non-discriminatory access and transparent tariff disclosure |
| **EVCify** | Turkish EV roaming & CPO aggregation platform connecting mid-tier and regional CPOs | OCPI 2.2.1 / partner gateway | Enables EPDK-compliant roaming onboarding for non-hub CPOs without Hubject/GIREVE contracts |

## 2. EPDK Roaming Rules & Hubject / GIREVE Classification

Under the **EPDK** (Energy Market Regulatory Authority) Charging Service Regulation in Türkiye:
- Licensed charging network operators (CPOs) must provide non-discriminatory access, publish live station availability and tariffs to EPDK Şarj@TR, and support interoperability agreements.
- International roaming hubs (**Hubject** and **GIREVE**) are optional for domestic Turkish CPOs; therefore, hub-only integration leaves major Turkish corridor networks unreachable unless complemented by direct bilateral **OCPI 2.2.1** connections.

| CPO | Hubject | GIREVE | Turkish Platform | EPDK Status | Route |
| --- | --- | --- | --- | --- | --- |
| **Trugo** | No | No | Ortak Dolaşım Platformu | Compliant certificate holder | Bilateral OCPI 2.2.1 (Wave-1) |
| **Esarj** | Yes | No | Ortak Şarj Platformu | Compliant certificate holder | Hubject primary + OCPI fallback |
| **ZES** | No | No | Ortak Dolaşım Platformu | Compliant certificate holder | Bilateral OCPI 2.2.1 (Wave-1) |
| **Voltrun** | No | No | EVCify | Compliant certificate holder | Bilateral OCPI 2.2.1 (Wave-2) |
| **Sharz.net** | No | No | Ortak Şarj Platformu | Compliant certificate holder | Bilateral OCPI 2.2.1 (Wave-2) |
| **Beefull** | No | No | EVCify | Compliant certificate holder | Bilateral OCPI 2.2.1 (Wave-3) |

## 3. Bilateral OCPI Coverage Plan per Non-Hub CPO

1. **Wave-1 (Corridor Priority — Trugo, ZES):**
   - Establish direct **OCPI 2.2.1** bilateral peering (`Credentials`, `Locations`, `Tariffs`, `Tokens`, `Sessions`, `CDRs`, `Commands`).
   - Enforce mTLS, idempotent CDR settlement, and EPDK Şarj@TR tariff reconciliation.
2. **Wave-2 (National Expansion — Voltrun, Sharz.net):**
   - Onboard via direct OCPI 2.2.1 or **EVCify** / **Ortak Şarj Platformu** roaming bridge.
   - Verify remote `START_SESSION` / `STOP_SESSION` and offline RFID whitelist rules.
3. **Wave-3 (Urban Density — Beefull):**
   - Complete bilateral OCPI 2.2.1 onboarding for urban AC/DC destination coverage.

## 4. Automated Validation

Run from `tools/`:

```bash
go run ./cmd/bilateralocpi-check ../docs/compliance/plt-26-non-hub-bilateral-ocpi.csv --spec ../docs/compliance/plt-26-non-hub-bilateral-ocpi-plan.md
```
