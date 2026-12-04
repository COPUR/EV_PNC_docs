# Guest Flow (A2 & A4), Mandatory >= 50 kW Card Terminal Comparison & Handoff (`TR-07` / `NAV-2`)

**Status:** draft for Engineering Lead review · **Ticket:** `NAV-2` (`TR-07`) · **OpenAPI contract:** [`docs/contracts/openapi/guest-flow-v1.yaml`](../contracts/openapi/guest-flow-v1.yaml)

## 1. Purpose and Scope

This document defines the tourist and ad-hoc (`AD_HOC_USER`) charging experience for the **İstanbul–Bodrum corridor pilot**, focusing on the two tourist-heavy southern segments defined in [scope.md](scope.md):

- **A2 (Southern variants):** `Söke → Didim / Akbük → Milas → Bodrum` (including Söke–Milas direct + Didim spur and Milas–Bodrum Airport). Primary test value: tourist queuing, guest onboarding (`AD_HOC_USER`), Didim continuity, high summer peak risk.
- **A4 (Bodrum final segment + Didim return):** `Milas → Bodrum` (AVM, hotel, marina, town center) and the Didim return link. Primary test value: arrival segment, guest conversion (`KPI-5 >= 40%`), direct-card price competitiveness (`K8`), and occupancy/idle alerts (`CP-IDLE-003`).

All guest interfaces enforce:
- **Localization (`TR-07`):** `Accept-Language` restricted to `tr`, `en`, `de`, `nl` across pre-start channel notices, KVKK consent prompts, and VAT-inclusive receipts.
- **Zero PII on wire & Kafka contracts (`ADR-0013`):** pseudonymous `guestSessionRef`, opaque `pspPaymentMethodToken`, and `consentGrantRef`; no TCKN, raw card PAN, CVV, email, phone, VIN, or plate.
- **Integer minor units (`TRY` kuruş / `EUR` cents):** zero floating-point money; daily FX rate (`fxRateMicros`) locked from quote/session start (`ADR-0006`).
- **Resilience & Observability (`ADR-0011`, `ADR-0022`, `ADR-0023`):** mandatory `Idempotency-Key` on mutations, `X-Request-ID`, W3C `traceparent`, and RFC 9457 `application/problem+json` (`ProblemDetails`) error responses.

---

## 2. A2 vs A4 Tourist Flow & Price Comparison

> **Data provenance note (`scope.md` §1):** Station names and power ratings below marked **(K)** come from unverified user scope notes and are **not** counted as K1 evidence until reconciled against EPDK / Şarj@TR (`CP-DATA-004`).

| Dimension | A2 — Southern Variants (`Söke → Didim → Milas`) | A4 — Final Segment (`Milas → Bodrum + Didim Return`) |
|---|---|---|
| **Corridor role (`CP-GEO-001`)** | Inter-city tourist & airport transit (`Milas–Bodrum Airport`, `Söke Novada AVM`, `Didim` spur) | Destination arrival & turnaround (`Bodrum AVM`, hotel, marina, center + `Didim` return) |
| **Unverified station context (K)** | `Söke` (Trugo, Shell, Novada AVM), `Didim` (ZES, HIZZLAN, Otojet, up to 180 kW), `Milas` (Pomelon AVM, airport, ZES / Trugo) | `Bodrum` (ZES Avenue AVM 400 kW, Trugo, hotel & AVM points), `Didim` (>9 DC points) |
| **Peak & queue dynamics** | High summer transit waves; airport arrival spikes; ferry/detour alternatives (`CP-PEAK-001..002`) | High summer destination saturation; hotel/AVM dwell time; 85% SoC end-condition & occupancy alerts (`CP-IDLE-003`) |
| **Channel selection (`CP-ACCESS-001..002`)** | 1. Hubject OICP (`ZES`), 2. Bilateral OCPI 2.2.1, 3. Guest `AD_HOC_USER`; lowest guest price wins, tie-broken by live status (`< 15 min`, `CP-DATA-001`) | Same 3-channel precedence; higher bilateral OCPI + destination `AD_HOC_USER` mix at marinas/hotels |
| **Primary tourist friction** | Foreign Visa/Mastercard 3DS latency, `EN/DE/NL` onboarding without Turkish phone/TCKN, EUR price clarity | Understanding post-85% DC idle/occupancy fees (`CP-IDLE-003`), direct POS vs app price spread (`K8`), VAT receipt export |
| **Pricing formula (`RESALE_ADR_0006`)** | `TRY/kWh` VAT-inclusive only (`CP-PRICE-001`): `(B2B_energy + non_energy / ref_kWh) × (1 + margin) × (1 + VAT)`; `margin <= 20%` (`CP-PRICE-002`) | Same fixed session-start `TRY/kWh` lock + `exceedsDirectCardBand` check against weekly field-checked CPO direct-card price (`CP-PRICE-003`) |
| **Agency fallback (`TR-01` Option E)** | If `TR-01` bars non-CPO eMSP resale: app switches to `AGENCY_TR01_OPTION_E`, shows CPO B2C `TRY/kWh` price (`merchantOfRecord=CPO`), earns commission | Same fallback; eliminates `K8` markup spread because the driver sees the CPO's own B2C tariff while preserving `EN/DE/NL` UX and `KPI-5` tracking |

### Illustrative `ADR-0006` Minor-Unit Calculation (Reference Example)

Using the integer minor-unit arithmetic enforced in [`tools/internal/contracts/guest_flow.go`](../../tools/internal/contracts/guest_flow.go):
- Illustrative B2B energy cost: `500` kuruş/kWh (`5.00 TRY/kWh`)
- Non-energy session fee folded over `referenceSessionKwh = 30` kWh: `1500` kuruş (`15.00 TRY` → `50` kuruş/kWh)
- Margin: `1200` bps (`12%`, within `<= 2000` bps cap) · VAT: `2000` bps (`20%`)
- Resulting `pricePerKwhMinor`: `(500 + 50) × 1.12 × 1.20 = 739.2 → 739` kuruş/kWh (`7.39 TRY/kWh` VAT-inclusive)
- Against an illustrative CPO direct card price of `650` kuruş/kWh (`6.50 TRY/kWh`), `+15%` threshold is `747.5` kuruş → `exceedsDirectCardBand = false` (`K8` compliant).

---

## 3. Mandatory `>= 50 kW` Highway DC Card Terminal vs Platform `AD_HOC_USER` Flow

| Aspect | Mandatory `>= 50 kW` DC Card Terminal (Physical POS) | Platform Guest Flow (`AD_HOC_USER` App / QR) |
|---|---|---|
| **Regulatory & protocol owner** | **CPO + Payment Terminal Provider (PTP)**. Exchanged via OCPI 2.3.0 `mod_payments` (`Terminal` object, data owner `PTP`); `EV_PNC` eMSP is **not** a party ([rfp/CHANGES.md](../rfp/CHANGES.md)). | **EV_PNC eMSP + PSP**. Platform mints ephemeral `AD_HOC_USER` OCPI token (`whitelist = NEVER`) and sends OCPI `StartSession` ([rfp-v2.md](../rfp/rfp-v2.md) §6.2). |
| **Coverage on A2 / A4** | Required by AFIR Art. 5 on EU TEN-T `>= 50 kW` DC; on Turkish pilot corridors physical POS presence varies by CPO/site (`DirectCardTerminalInfo.physicalPosPresent`). | Works at **every** reachable Hubject OICP or bilateral OCPI `>= 50 kW` DC and `< 50 kW` AC/DC EVSE regardless of physical POS availability. |
| **Foreign card & wallet UX** | Tap-to-pay EMV contactless at charger kiosk; no app install, but hardware screen often TR-only and exposed to weather/offline POS outages. | Foreign Visa/Mastercard + **Apple Pay / Google Pay** via PSP tokenization (`pspPaymentMethodToken`), 3DS challenge URI, localized `tr/en/de/nl` UI. |
| **Pricing & FX visibility** | CPO's direct B2C `TRY/kWh` tariff (`CP-PRICE-003` baseline); DCC/FX spread determined by card issuer/acquirer. | Fixed session-start `TRY/kWh` VAT-inclusive quote (`ADR-0006` or `TR-01` Option E) with transparent locked `EUR` equivalent (`fxRateMicros`). |
| **PnC failure fallback (`CP-PNC-002`)** | Requires driver to unplug/re-initiate physically at terminal kiosk. | Same-screen instant fallback from failed Plug&Charge to `AD_HOC_USER` pre-auth without leaving the app. |
| **Receipts & KPI telemetry** | Paper/QR receipt from PTP/CPO; invisible to `EV_PNC` conversion (`KPI-5`) unless polled manually. | Digital itemized VAT receipt (`GET /v1/guest/receipts/{paymentId}`) + CDR-reconciled `KPI-5` conversion (`>= 40%` target) and `K8` band monitoring. |

---

## 4. Contract Handoff to `C-12` (`PAY-11`) and `P2-04` (`PAY-4`)

### 4.1 Handoff to `C-12` (`PAY-11` — Guest Payment Orchestration & Idempotent Pre-Auth)

Owning repo: `EV_PNC_payments` (orchestrating PSP + `EV_PNC_ocpi-emsp` `StartSession`).

1. **Endpoint contract:** Implement `POST /v1/guest/preauthorizations` matching `GuestPreauthRequest` / `GuestPreauthResponse` in [`guest-flow-v1.yaml`](../contracts/openapi/guest-flow-v1.yaml).
2. **Idempotency & Saga (`ADR-0011`, `ADR-0022`):**
   - Enforce mandatory `Idempotency-Key` (UUIDv4) stored atomically in PostgreSQL before any PSP call (`one hold per (paymentId, kind)`).
   - Bind `quoteId` (including locked `pricingModel`, `pricePerKwhMinor`, and `fxRateMicros`) to `paymentId` so session price never drifts after start (`CP-PRICE-001`).
   - Persist state transitions in the transactional outbox and publish `ev.payment.payment-state-changed.v1` keyed by `paymentId` (Redis Pub/Sub strictly banned for payment state per `ADR-0022`).
3. **OCPI `AD_HOC_USER` dispatch:**
   - Verify `consentGrantRef` (fail-closed `503` / deny if consent store is unreachable per `ADR-0022`).
   - Mint `AD_HOC_USER` token with `whitelist = NEVER` and invoke `StartSession`; support `REQUIRES_3DS_ACTION` for foreign card issuers.
4. **Security & Observability:**
   - Accept only opaque `pspPaymentMethodToken` (`FOREIGN_CARD`, `DOMESTIC_CARD`, `APPLE_PAY`, `GOOGLE_PAY`); never log or persist PAN/CVV/TCKN (`ADR-0013`).
   - Echo `X-Request-ID` and propagate W3C `traceparent` into Kafka/outbox headers (`ADR-0023`), returning RFC 9457 `ProblemDetails` on all non-2xx paths.

### 4.2 Handoff to `P2-04` (`PAY-4` — Phase 2 Pricing Quote, CDR Capture & Localized Receipts)

Owning repos: `EV_PNC_pricing`, `EV_PNC_payments`, `EV_PNC_mobile`.

1. **Channel & Quote endpoints (`EV_PNC_pricing` / `EV_PNC_api-gateway`):**
   - Implement `GET /v1/guest/evses/{evseUid}/channel` (`CP-ACCESS-001..002`, `DirectCardTerminalInfo` for `>= 50 kW` DC comparison) and `POST /v1/guest/quotes` in integer minor units (`TRY` / `EUR`).
   - Enforce `marginBps <= 2000` (20% ceiling per `CP-PRICE-002`; return `422 ProblemDetails` above cap) and emit `exceedsDirectCardBand = true` when quote > `+15%` above `directCardPricePerKwhMinor` (`K8`).
   - Support feature-flagged switching between `RESALE_ADR_0006` (`merchantOfRecord = EMSP`) and `AGENCY_TR01_OPTION_E` (`merchantOfRecord = CPO`, tracking `agencyCommissionBps`) pending `TR-01` legal sign-off.
2. **CDR Capture & Receipt endpoint (`EV_PNC_payments` / `EV_PNC_invoicing`):**
   - Idempotently consume `ev.roaming.cdr-received.v1` (`ADR-0011` `ce_id` deduplication), capture final `totalCapturedMinor` in `TRY`/`EUR` minor units using the session-start locked unit price, and release unused pre-auth (`preauthReleasedMinor`).
   - Expose `GET /v1/guest/receipts/{paymentId}` returning `GuestReceiptResponse` with `energyDeliveredWh`, VAT breakdown (`vatRateBps`, `vatAmountMinor`), `agencyCommissionMinor` (when Option E applies), and localized summary in `tr | en | de | nl`.
3. **Mobile Integration (`EV_PNC_mobile`):**
   - Generate TypeScript OpenAPI clients directly from `docs/contracts/openapi/guest-flow-v1.yaml` (`ADR-0012`), pass `Accept-Language`, `X-Request-ID`, `traceparent`, and `Idempotency-Key` on all guest requests, and never embed PSP secret keys in mobile bundles.
