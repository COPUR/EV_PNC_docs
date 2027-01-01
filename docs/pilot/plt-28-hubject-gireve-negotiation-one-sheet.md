# PLT-28 (B-01): Hubject and GIREVE Commercial Negotiation One-Sheet

> **Public repository note.** Per [docs/index.md](../index.md) and [go-no-go.md](go-no-go.md), this public repository never publishes the actual `K6` EUR ceiling (`K6_CAP` stays off-repo in the Product Owner's private working files so walk-away authority is never disclosed to counterparties). All Ackerman steps below are parameterized as exact fractions of the private per-hub ceiling `K6_hub` and illustrated on a non-binding `1,000.00`-unit index (`1.0000 x K6_hub`) ending on a precise non-round final offer (`997.35` index units). Zero personal contact details or outreach threads appear in this file.

- **Card:** `PLT-28` (`[B-01] Negotiation one sheet for Hubject and GIREVE terms`) · **Epic:** E2 Roaming hubs: Hubject and GIREVE · **Iteration:** I1 · **Points:** 2 · **Owner:** BizDev agent
- **Gate Dependencies:** Feeds **Gate K6** (`Hub ücretleri ve asgari süre <= 12 ay`), **Gate K1-H** (Hubject ZES corridor coverage), **Gate K2** (Plug&Charge CCP reachability), **Gate K4** (blocking legal & `KVKK` Art. 9 / `GIREVE GTC Art. 14` gate), and **Gate K7** (Turkish legal entity + EUR invoicing) in [go-no-go.md](go-no-go.md)
- **Related ADRs & Playbooks:** [ADR-0002](../adr/0002-hubject-online-emp.md) (`Hubject online EMP`), [ADR-0003](../adr/0003-plugcharge-port.md) (`One Plug&Charge port, two ecosystem adapters`), [ADR-0005](../adr/0005-hub-sequencing.md) (`Asymmetric parallel hub sequencing`), [plt-16-cpo-negotiation-one-sheet-and-loi.md](plt-16-cpo-negotiation-one-sheet-and-loi.md) (`CPO negotiation & LOI`), [p0-04-counsel-package-register.md](../compliance/p0-04-counsel-package-register.md) (`TR-04`, `TR-05`, `TR-23`)
- **Traceability:** `UC-PLT-30` / `PLT-FS-09` / `PLT-F37`
- **Gherkin:** `docs/pilot/acceptance/plt/37_hubject_gireve_negotiation_playbook.feature`
- **WorkflowIdPattern:** `/plt/hub-negotiation-playbook/corridor-pilot-readiness/mvp-1/hubject-gireve-negotiation/v01/prepare-hub-one-sheet`
- **Automated Validator:** `tools/cmd/hubneg-check` (`tools/internal/hubneg`)

---

## Human-Led Meeting Governance

**Human runs the meetings.** All live Hubject GmbH and GIREVE SAS commercial calls, fee counter-offers, contract redlines (`GIREVE GTC 1.0.0`, `OPEN!/BOOST!`, `Hubject AUP`), and final gate decisions are conducted exclusively by the human BizDev lead and accountable Product Owner. Under Decision Rule 1 of [go-no-go.md](go-no-go.md), no hub contract is signed unless blocking gates `K4` and `K5` pass alongside `K6` and `K7` (failing which engineering executes **Fallback Option E**, the hub-less bilateral OCPI + guest corridor pilot). AI agents prepare this playbook and run `hubneg-check` completeness verification only; agents never contact external parties or make commercial commitments.

---

## 1. Per-Hub Commercial Targets and Ackerman Ladder Toward `K6`

### Asymmetric Track Targets (`ADR-0002`, `ADR-0003`, `ADR-0005`)

| Dimension | Hubject GmbH (`OICP 2.3` + `OPCP` Evaluation) | GIREVE SAS (`PNCP` Managed Plug&Charge Only) | Gate / Walk-Away Rule |
| :--- | :--- | :--- | :--- |
| **Primary Pilot Scope** | Online EMP roaming on `OICP 2.3` (`eRoamingAuthorizeStart` <= 10s, CDR push + daily reconciliation) to unlock ZES corridor EVSEs (`K1-H`), plus `OPCP` Plug&Charge pricing comparison (`K2`). | Standalone **`PNCP`** managed Plug&Charge (*"Create CC, build and sign, store in CCP"*, `ISO 15118-2`, mTLS) **without** purchasing a `BOOST!` roaming licence (`BOOST!` deferred to Phase 5 per `ADR-0005`). | If `K1-H` and `K2` fail, or combined Year-1 cost exceeds `K6`, invoke **Fallback E** (hub-less pilot). |
| **Fee Structure Target** | Waived or Pilot-capped Year-1 onboarding + base platform fee; variable per-CDR/session fee active only on settled production sessions after ZES activation in HBS. | Standalone Year-1 `PNCP` certificate-issuance + CCP lookup tier decoupled from `BOOST!` roaming marketplace fixed fees; pre-production sandbox fee credited toward production. | Total Year-1 commitment across active hub(s) `<= K6_CAP` (held privately by PO; scope decision tracked in `DEC-10` / `G-01`). |
| **Contract Duration & Exit** | Initial contract term **`<= 12 months`** (`12-month` pilot ceiling, zero automatic multi-year lock-in, clean non-renewal notice `<= 60` days). | Initial contract term **`<= 12 months`** (`12-month` pilot ceiling, explicit right to terminate or migrate to own MO PKI port per `ADR-0003` hybrid exit). | Any mandatory lock-in above `12 months` fails **Gate K6** closed. |
| **Legal & Entity Readiness** | Contract directly with Turkish legal entity in `EUR` (`K7` / `TR-04`), incorporating `KVKK` Art. 9 cross-border transfer addendum (`K4` / `TR-05`) and `Hubject AUP` review (`TR-23`). | Contract directly with Turkish legal entity in `EUR` (`K7` / `TR-04`), reconciling `GIREVE GTC Art. 14` with `KVKK` Art. 9 transfer schedule (`K4` / `TR-05`, `TR-23`). | No signature before `K4` written counsel clearance and `K5` `TR` EMAID/Provider ID confirmation. |

### Buyer's Ackerman Bargaining Ladder (`65% -> 85% -> 95% -> 100%` of `K6` Ceiling)

When negotiating an annual Year-1 total cost envelope (`Onboarding + Annual Fixed + Minimum Commit`) *upward* from our opening buyer anchor toward the private per-hub walk-away ceiling `K6_hub` (where `K6_Hubject + K6_GIREVE <= K6_CAP` under the two-hub total rule in [go-no-go.md](go-no-go.md)), apply strict **tapering concessions** (`+20%`, `+10%`, `+5%`) paired with non-cash trades at every step and ending on a **precise non-round number**:

| Ackerman Step | % of Private `K6_hub` Ceiling | Concession Delta | Formula Applied by Human Negotiator (Off-Repo Sheet) | Illustrative Index (`1,000.00` Dummy Units = `K6_hub`, Not EUR) | Mandatory Non-Cash Condition Attached |
| :--- | :---: | :---: | :--- | :---: | :--- |
| **Step 1 — Opening Anchor** | **`65%`** | — | `Offer_1 = round_50(0.6500 * K6_hub)` | `650.00` | Frame around Year-1 corridor ramp (`1` domestic CPO on Hubject; `0` on GIREVE) + pre-built canonical adapter readiness (`K9`). |
| **Step 2 — First Counter** | **`85%`** | `+20 pp` | `Offer_2 = round_25(0.8500 * K6_hub)` | `850.00` | Trade **Pilot Reference** (co-authored Türkiye corridor case study) + committed **Plug&Charge Volume** routing on `M` + `A1..A4`. |
| **Step 3 — Second Counter** | **`95%`** | `+10 pp` | `Offer_3 = round_10(0.9500 * K6_hub)` | `950.00` | Require written acceptance of **Term `<= 12 months`** (no auto-renewal lock-in) and pre-drafted **`KVKK` Art. 9 Clause** (`K4`). |
| **Step 4 — Hard Ceiling (Final Offer)** | **`100%`** *(less precision offset)* | `+5 pp` *(tapering)* | `Offer_4 = (1.0000 * K6_hub) - delta_precise` *(non-round digits, e.g., `.35` / `7.35`)* | **`997.35`** | **Final number.** Precise non-round figure signals calculated Finance/PO budget exhaustion; above `100%` of `K6_hub`, walk away to **Fallback Option E**. |

> **Why `997.35` (precise non-round final number) instead of `1,000.00`:** In Chris Voss's Ackerman system, a round `100%` number invites *"split the difference"*, whereas a precise odd decimal/integer derived from the Product Owner's private `K6_hub` tax/FX worksheet (`K7` reverse-charge VAT `KDV-2` + FX buffer) communicates an audited hard boundary that cannot be stretched by another euro.

---

## 2. Four Mandatory Non-Cash Terms to Trade

Never concede on the `65% -> 85% -> 95% -> 100%` ladder without extracting reciprocity across these four non-cash levers:

### 1. Pilot Reference
- **Give:** Named Türkiye / Istanbul–Bodrum corridor lighthouse **pilot reference** and joint technical case study (covering multi-route EV navigation, queue avoidance `KPI-1`, and `ISO 15118-2` Plug&Charge execution, subject to mutual written sign-off after the pilot).
- **Get:** First-year regional market-entry fee waiver or pilot tier pricing, plus named technical onboarding point-of-contact to hold Hubject onboarding within `<= 90` days and GIREVE `PNCP` certification within `<= 30` days.

### 2. Plug&Charge Volume
- **Give:** Dedicated **`ISO 15118-2` Plug&Charge volume** commitment from our corridor pilot cohort (`ADR-0003` single Plug&Charge port routing `EMAID`/`PCID` enrollments and `CCP` contract installations to the selected production hub under `Gate K2` and `Gate K3`).
- **Get:** Unbundled `PNCP` access on GIREVE (no forced `BOOST!` roaming bundle) or waived Year-1 `OPCP` base PKI fee on Hubject, with per-certificate fees tied strictly to active vehicle enrollments rather than idle minimum blocks.

### 3. KVKK Clause
- **Give:** Ready-to-sign, counsel-vetted **Turkish Law No. 6698 (`KVKK` Art. 9 / `TR-05`) cross-border data-transfer schedule** (aligned with EU Standard Contractual Clauses, 5-business-day KVKK Authority notification workflow, 90-day H3 resolution-8 location reduction per `ADR-0013`, and `GIREVE GTC Art. 14` / Hubject DPA terminology) so the hub's EU legal team incurs zero Turkish-law drafting cost.
- **Get:** Mutual DPA/GTC execution satisfying blocking **Gate K4** without requiring unlawful blanket B2C consent workarounds or stripping controller rights.

### 4. Term `<= 12 Months`
- **Give:** Fast commercial signature immediately following the `2026-12-07` gate (`go-no-go.md`) once `K4`/`K5` clear, plus pre-verified mock-tested `OICP 2.3` / `PNCP` mTLS integration (`K9`) that minimizes hub support hours.
- **Get:** Initial contract **term `<= 12 months`** (`12 months` maximum initial commitment, zero multi-year lock-in, explicit gate-aligned exit or renewal clause, and clean PKI portability so moving to hybrid/own MO PKI later per `ADR-0003` incurs no exit penalty).

---

## 3. Accusation Audit

Disarm counterparty skepticism in the first 90 seconds of the opening call before Hubject or GIREVE raises standard rate-card defenses:

| Counterparty Fear | Verbatim Accusation-Audit Opener (Human Lead) | Strategic Reframe |
| :--- | :--- | :--- |
| **Low current Turkish hub density & early-stage profile** | *"You are probably looking at our brief and thinking: here is **a Turkish start-up with almost no CPOs on your hub** today, asking for a 12-month pilot structure and custom legal language before bringing Western European transaction volume."* | Naming the exact asymmetry (`ADR-0005`: only ZES on Hubject in Türkiye; zero Turkish CPOs on GIREVE today) removes their anchor for charging full EU enterprise fixed fees while positioning us as their lowest-friction Türkiye lighthouse eMSP. |
| **High onboarding support burden vs. small Year-1 ticket** | *"It probably looks like certifying an online EMP with a 10-second authorization budget—or a standalone Plug&Charge client—will consume as much of your integration engineers' time as a tier-one OEM, for a fraction of the Year-1 licence fee."* | Pivot immediately to `K9`: our edge translator (`ADR-0001`), online `OICP 2.3` adapter (`ADR-0002`), and `PNCP` mTLS client (`ADR-0003`) are built and fault-tested against local mock hubs *before* onboarding starts. |
| **Legal redline drag (`KVKK` vs. EU standard GTCs)** | *"Your legal team may worry that signing with a Turkish entity means weeks of unfamiliar local data-protection redlines on `GTC Art. 14` or your standard DPA."* | Present our pre-packaged `TR-05` / `KVKK` Art. 9 schedule (`P0-04`) mapped clause-by-clause to EU GDPR/SCC concepts so legal review is confirmatory rather than generative. |
| **Cherry-picking Plug&Charge without full roaming lock-in** | *"To GIREVE specifically: it might feel like we are trying to cherry-pick `PNCP` certificate pools without buying `BOOST!` roaming, and then walk away after 12 months."* | Clarify `ADR-0005`: `BOOST!` adds zero domestic EVSEs in Didim/Bodrum today, whereas a successful 12-month Türkiye `PNCP` pilot creates the exact cross-border driver base that justifies `BOOST!` in Phase 5 (`outbound Turkish drivers to Europe`). |

---

## 4. Calibrated Questions (`How` / `What`)

Use open-ended `"How"` and `"What"` questions to induce the hub representative to solve our `K6`, `K1-H`, `K2`, and `K4` constraints internally:

1. **Asymmetric market-entry pricing (`Both Hubs — K6`):** *"How am I supposed to justify a full European roaming fixed fee to our Product Owner when Türkiye currently has almost no domestic CPOs live on the hub (`ADR-0005`)?"*
2. **12-month pilot term boundary (`Both Hubs — K6`):** *"What 12-month pilot structure have you used for new-country eMSP entrants so both sides prove live session volume before locking into multi-year tiers?"*
3. **ZES reachability & timeline (`Hubject — K1-H`):** *"What has to happen on both your side and ZES's side in the HBS portal so online EMP authorization (`ADR-0002`) goes live well inside your three-month median onboarding window?"*
4. **Cross-pool Plug&Charge interoperability (`Hubject & GIREVE — K2 / ADR-0003`):** *"Following the Hubject–GIREVE–Irdeto interoperability announcement, how does a contract certificate stored in your CCP resolve today when queried by a Turkish corridor CPO?"*
5. **Unbundling standalone `PNCP` (`GIREVE — ADR-0005 Q1`):** *"How can we scope Year 1 strictly to standalone `PNCP` ('create, build, sign and store') now, with an explicit milestone trigger to add `BOOST!` roaming in Phase 5 when cross-border EU corridor trips launch?"*
6. **Legal & `KVKK` clearance speed (`Both Hubs — K4 / K7`):** *"What would make it effortless for your legal counsel to attach our pre-drafted `KVKK` Art. 9 transfer schedule alongside your standard `EUR` contract with our Turkish entity?"*

---

## 5. Three Black Swans Per Hub

In negotiation theory, **Black Swans** are hidden, high-leverage facts, incentives, or constraints on the counterparty's side that—once uncovered by the human negotiator—change the deal terms fundamentally:

### Hubject Black Swans
1. **`HBJ-BS-1` — ZES HBS bilateral acceptance & tariff-push bottleneck (`K1-H` hidden dependency):** Signing an `OICP 2.3` EMP agreement with Hubject does **not** automatically turn on ZES charging; ZES must still accept the EMP relationship/commercial offer in HBS and enable online authorization routing (`ADR-0002` notes online/broadcast flags default to *off* in HBS). *Leverage:* Tie Year-1 fixed fee commencement or Step 2/3 concessions to confirmed ZES HBS activation (`K1-H`), not mere contract signature.
2. **`HBJ-BS-2` — Post-June-2025 Hubject–GIREVE–Irdeto PnC interop commercial asymmetry (`ADR-0003`):** Hubject's `OPCP` V2G PKI faces price competition if certificates created in GIREVE `PNCP` can already be fetched across bridged pools—or conversely, if the bridge is not yet active for Türkiye `WMI`/`SECC` roots (`PLT-27` / `TR-11`), Hubject holds exclusive `PCP`/V2G Root leverage. *Leverage:* Force written clarity on `K2` and `TR-11` (`Togg NL1` in `PCP`) before conceding any `OPCP` fixed fee.
3. **`HBJ-BS-3` — Regional expansion logo KPI vs. engineering support-cost fear:** For a region where Hubject currently has sparse domestic eMSP/PnC density, Hubject BD reps often have discrete *"new market / Plug&Charge active EMP"* targets while their solution architects veto discounts for unprepared startups that flood support during the 3-month certification. *Leverage:* Demonstrating a passing `OICP 2.3` online-authorize (`< 10s`) + daily CDR reconciliation harness (`K9`) unlocks pilot fee flexibility that pure price haggling never gets.

### GIREVE Black Swans
1. **`GIR-BS-1` — Unwritten standalone `PNCP` packaging flexibility (`ADR-0005` Question 1):** Publicly GIREVE markets `OPEN!/BOOST!` roaming alongside `PNCP`, leaving standalone `PNCP` availability ambiguous (`ADR-0005`). Internally, because `PNCP` (*"create, build, sign and store"*) runs as a distinct managed PKI/CCP service line, GIREVE commercial leads can decouple `PNCP` from `BOOST!` when `BOOST!` offers zero domestic CPOs in the buyer's country. *Leverage:* Eliminate the entire roaming base fee from Year-1 `K6` exposure.
2. **`GIR-BS-2` — Zero Turkish CPO footprint creates a first-mover lighthouse gap:** Unlike Western Europe, GIREVE currently has **no Turkish CPOs** on its roaming hub (`ADR-0005`). Securing the first production `ISO 15118-2` `PNCP` eMSP reference in Türkiye—plus a reusable `GTC Art. 14` ↔ `KVKK` Art. 9 legal schedule—lowers GIREVE's barrier to pitching Turkish CPOs later. *Leverage:* Trade the Türkiye **Pilot Reference** and **`KVKK` Clause** template directly against `PNCP` onboarding fees.
3. **`GIR-BS-3` — Post-`2026-09-22` mandatory mTLS migration onboarding friction (`ADR-0003`):** Since GIREVE enforced mandatory mutual TLS across `PNCP` on `2026-09-22`, prospective eMSPs frequently stall between pre-production and production due to client-certificate/key-vault (`TR-18`) misconfiguration, delaying GIREVE's billable go-live recognition. *Leverage:* Arriving at pre-production with mTLS key-vault rotation already engineered (`K9`) lets us trade fast technical go-live certainty for a `<= 12-month` capped pilot tier.

---

## 6. Automated Validation (`Go 1.27`, Zero Python per `ADR-0021`)

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/hubneg ./cmd/hubneg-check
go run ./cmd/hubneg-check ../docs/pilot/plt-28-hubject-gireve-negotiation-one-sheet.md
```
