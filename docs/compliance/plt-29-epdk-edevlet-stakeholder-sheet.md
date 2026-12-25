# PLT-29: EPDK and e-Devlet Stakeholder Engagement One-Sheet

- **Card:** `PLT-29` (Epic E7: National enabler — EPDK and e-Devlet | Owner: BizDev agent | Iteration: I3 | Points: 2)
- **Traceability:** `UC-PLT-20` / `PLT-FS-08` / `PLT-F38`
- **Gherkin:** `docs/pilot/acceptance/plt/38_epdk_edevlet_stakeholder_sheet.feature`
- **Goal:** Prepare the technical workshop with **EPDK** and **e-Devlet** around an open-source, zero-state-cost national roaming & consent enabler.

## 1. Accusation Audit

Open the workshop by naming the elephant in the room upfront:

> "It probably sounds like **a private company asks the state to host infrastructure** for its own commercial benefit, creating vendor lock-in, operational burden, and legal exposure for EPDK and e-Devlet."

**Clarification:** We are NOT asking EPDK or e-Devlet to fund, build, or grant exclusive access to a private platform. Every licensed CPO and eMSP in Türkiye gets identical, open-standard interfaces under public governance.

## 2. Their Likely Needs and Fears

| Dimension | EPDK & e-Devlet Fear / Need | Concrete Mitigation in Our Proposal |
| --- | --- | --- |
| **Data quality** | Stale, inconsistent, or unverified CPO tariff and availability feeds undermining Şarj@TR public trust | Schema-validated OCPI 2.2.1 ingestion, automated freshness SLAs, and transparent quality telemetry per licensed operator |
| **Liability** | Regulatory, KVKK privacy, or financial settlement liability falling on the state if a private operator misbehaves | Strict separation: state/e-Devlet handles identity/consent verification only; commercial billing, CDR settlement, and SLA liability stay with licensed CPOs/eMSPs |
| **Build cost** | Multi-year public procurement, budget approval, and engineering build cost to stand up a national enabler | **No state build cost**: full open-source reference implementation, test harness, and deployment manifests delivered at zero license or build fee |

## 3. Our Offer

- **Open-source reference implementation** (Apache-2.0 / MIT compatible) of the national EV data & consent bridge, including OpenAPI/OCPI contracts, conformance testkit, and Kubernetes/Terraform deployment blueprints.
- **No state build cost** and zero vendor lock-in: EPDK and e-Devlet can audit every line of code, self-host or delegate operations to any public-sector operator, and onboard every licensed CPO on equal terms.
- **Pilot-first de-risking:** Start with a bounded corridor pilot using synthetic/opt-in test data before any production e-Devlet integration.

## 4. Calibrated Questions for the Technical Workshop

- How would EPDK prefer to verify **data quality** and freshness from licensed CPOs without taking on day-to-day operator support?
- What boundary between e-Devlet consent verification and private eMSP billing would eliminate institutional **liability** concerns for your legal and security teams?
- What security, KVKK, and audit-log requirements would an **open-source reference implementation** need to satisfy before a sandbox pilot is approved?
- How can we structure the technical workshop and sandbox so your engineering team can evaluate the architecture with **no state build cost** and minimal staff time?
- What would make a national EV roaming and consent reference implementation genuinely useful to EPDK's Şarj@TR roadmap over the next 12 months?

## 5. Automated Validation

Run from `tools/`:

```bash
go run ./cmd/stakeholdersheet-check ../docs/compliance/plt-29-epdk-edevlet-stakeholder-sheet.md
```
