# GIREVE Support Hours, SLA Gap Analysis, Cover Plan & ECHX Roles (`TR-28` / `PLT-50`)

- **Card**: `PLT-50` (`TR-28`)
- **Use Case**: `UC-PLT-30` (Roaming Hub Commercial Negotiation Playbook)
- **Feature**: `PLT-F83` (`docs/pilot/acceptance/plt/83_gireve_sla_echx_roles.feature`)
- **Workflow ID**: `/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/gireve-sla-gap-plan/v01/publish-sla-cover-plan`
- **Owner**: Product owner (`PLT Platform` / `ROA Roaming` coordination)
- **Related Controls**: `TR-23` (PO-held GIREVE GTC 1.0.0 legal review), `ADR-0004` (`docs/adr/0004-echx-ocpi-only.md`), `ADR-0005` (`docs/adr/0005-hub-sequencing.md`)

---

## 1. GIREVE GTC Annex 1 & Annex 4 Reading Audit

Epistemic status follows `docs/compliance/p0-04-counsel-package-register.md`: **`F`** = verified platform fact; **`U`** = unverified clause inside PO-held vendor PDFs (`GIREVE GTC 1.0.0` Annex 1 & Annex 4 are private vendor documents not committed to Git and must be confirmed by the Product Owner + Legal counsel before signing under Gate `K4`).

| Source | Scope | Epistemic Status | Verification Items Before Signing (`K4`) |
|---|---|---|---|
| **GTC Annex 1** | Service description, IOP/PNCP operating hours, support desk hours (CET/CEST business hours vs. 24/7 P1), supported languages (EN/FR) | `U` (PO-held PDF) | Confirm exact CET/CEST desk hours, French public holiday exclusions, P1 emergency phone/ticket channel, and whether PNCP shares IOP support hours. |
| **GTC Annex 4** | Availability SLA targets, response/resolution times by severity, planned maintenance notice windows, and service-credit remedies | `U` (PO-held PDF) | Confirm monthly IOP availability percentage, P1/P2/P3 response & workaround SLAs, scheduled maintenance blackout windows, and credit caps. |
| **Platform 24/7 Turkish Line** | Driver-facing corridor support in `Europe/Istanbul` (UTC+3), Turkish language L1, 24/7/365 coverage for failed starts and payments | `F` (Platform commitment) | Operationalized by `runbooks/pilot-prod-oncall.md` (`PLT-46`) and `hub-gateway` circuit breakers. |

---

## 2. Gap Analysis Against 24/7 Turkish Driver Support & Operational Cover Plan

Every gap between GIREVE's European hub support model (`Annex 1` / `Annex 4`) and our 24/7 Turkish driver support line is tracked in `docs/pilot/plt-50-gireve-sla-gaps.csv` with a mandatory cover plan:

1. **GAP-01 (`Annex 1`, `U`) — Business-Hours & Time-Zone Offset (CET/CEST vs. UTC+3)**: Turkish drivers charge evenings, weekends, and Turkish holidays when a French business-hours hub desk may be closed or 1–2 hours behind `Europe/Istanbul`.
   - **Cover Plan**: Our 24/7 Turkish L1 desk owns driver resolution directly (remote session retry, alternative CPO routing via Hubject or direct OCPI, or guest-start fallback) without blocking on GIREVE ticket response.
2. **GAP-02 (`Annex 1`, `U`) — Language Mismatch (EN/FR Hub Desk vs. Turkish Driver Line)**: GIREVE L2 support operates in English/French while Turkish corridor drivers require Turkish-language support.
   - **Cover Plan**: Turkish L1 desk translates driver reports into structured English L2 tickets carrying `X-Correlation-ID`, `X-Request-ID`, `OCPI-from/to` headers, and redacted logs (`TR-18`).
3. **GAP-03 (`Annex 1`, `U`) — PNCP vs. IOP Support Boundary**: Plug&Charge (`PNCP`) certificate/webhook issues may follow separate escalation paths from OCPI IOP support.
   - **Cover Plan**: Maintain independent `hub-gateway` health probes for IOP and PNCP; on PNCP degradation, fall back automatically to app/RFID start (`ISO 15118` fallback ladder) while opening an L2 ticket.
4. **GAP-04 (`Annex 4`, `U`) — Unconfirmed P1 Response/Resolution SLA vs. Stranded Driver Tolerance**: Even under a hub SLA, hub-level P1 recovery can exceed a stranded driver's 5-minute tolerance at a highway charger.
   - **Cover Plan**: Enforce 10-second upstream timeout + circuit breaker in `hub-gateway`, pre-cache nearby multi-operator corridor EVSEs, and empower L1 to issue courtesy charge credits or redirect drivers immediately.
5. **GAP-05 (`Annex 4`, `U`) — Planned Maintenance Windows Overlapping Turkish Peak Travel**: European night/weekend maintenance windows can coincide with Turkish evening/holiday corridor travel peaks.
   - **Cover Plan**: Ingest hub maintenance notices into the operations calendar, pre-flag affected GIREVE-only stations as degraded in the route planner, and route drivers to Hubject or direct-OCPI corridor CPOs during maintenance.
6. **GAP-06 (`Annex 4`, `U`) — Late CDR / Billing Reconciliation Delay During Hub Outages**: Hub store-and-forward retries can delay CDR arrival past immediate driver receipt expectations.
   - **Cover Plan**: Surface "receipt pending reconciliation" state in the driver app, keep payment capture idempotent (`payment_ledger`), and run automated post-recovery CDR reconciliation without double-charging.

---

## 3. ECHX (e-clearing.net) Operational Roles Matrix (Phase 5)

Per `ADR-0004`, Phase 5 integration with e-clearing.net (`ECHX`) uses **OCPI 2.2.1 only** (no OCHP/OCHPdirect client). Operational responsibilities are separated as follows:

| Role | Party | Core Operational Responsibilities on ECHX |
|---|---|---|
| **eMSP (Our Platform)** | `EV_PNC` (`PLT` / `ROA` squads) | Driver onboarding, token/contract lifecycle, 24/7 Turkish L1 driver support, OCPI 2.2.1 client & command initiation, billing/invoicing, and dispute escalation. |
| **Hub / Clearing House** | `e-clearing.net` (`ECHX`) | OCPI 2.2.1 message routing, OCHP-to-OCPI protocol translation (for legacy OCHP CPOs; subject to `Q-EC-04` live-auth confirmation), party directory, and hub availability/status reporting. |
| **Connected CPO** | European / Partner CPOs | Physical EVSE uptime, real-time EVSE status, physical session execution, meter values, and authoritative CDR generation. |
| **L1 / L2 Escalation Split** | `EV_PNC` On-Call -> `ECHX` / CPO | `EV_PNC` L1 handles all driver-facing recovery immediately; L2 DevOps escalates transport/routing faults to `ECHX` and physical charger faults to the CPO. |

---

## 4. Verification Command

```bash
cd tools && go run ./cmd/girevesla-check ../docs/pilot/plt-50-gireve-sla-cover-plan-and-echx-roles.md ../docs/pilot/plt-50-gireve-sla-gaps.csv
```
