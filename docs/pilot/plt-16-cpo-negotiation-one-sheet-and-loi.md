# PLT-16 (P0-10): CPO Negotiation One-Sheet and Pilot LOI Template

> **Public repository note.** This document contains no confidential hub fee caps (`K6`), no private pricing tables, and no personal contact details. Commercial thresholds remain in the owner's private working files; see [go-no-go.md](go-no-go.md).

- **Card:** `PLT-16` (`P0-10`) · **Epic:** E6 Corridor pilot, KPIs and launch · **Iteration:** I2 · **Owner:** BizDev agent
- **Dependencies:** `P0-09` (Corridor CPO Coverage Matrix), `B-01` (Commercial Positioning)
- **Traceability:** `UC-PLT-23` / `PLT-FS-09` / `PLT-F26`
- **Gherkin:** `docs/pilot/acceptance/plt/26_cpo_negotiation_loi_template.feature`
- **WorkflowIdPattern:** `/plt/cpo-negotiation-loi/corridor-pilot-readiness/mvp-1/cpo-negotiation-playbook/v01/prepare-cpo-loi`

---

## Human-Led Meeting Governance

**Human runs the meetings.** All live Charge Point Operator (CPO) outreach, commercial negotiations, redlines, and Letter of Intent (LOI) signatures are conducted exclusively by the human BizDev lead or accountable owner. AI agents prepare this playbook, maintain traceability, and run `cpoloi-check` completeness verification only; agents never initiate external outreach, negotiate terms, or sign commitments.

---

## 1. Accusation Audit

Open every CPO pilot conversation by naming the toughest fears upfront before pitching features:

| Anticipated CPO Objection | Tactical Empathy Opener (Accusation Audit) | Evidence-Backed Reframe |
| :--- | :--- | :--- |
| **"You will steal our customers."** | *"You are probably thinking we are just another aggregator that wants to sit between you and your drivers and steal your customers away from your own app."* | We target incremental corridor and guest demand—drivers who are not loyal to a single CPO app or who are stuck behind peak-weekend queues—and route them to your under-utilized DC bays with full CPO brand attribution. Your direct app and RFID customers remain 100% yours. |
| **"You will undercut our direct tariff or erode our margin."** | *"It probably looks like a roaming partner will squeeze your kWh margin or confuse drivers with inconsistent pricing."* | You set your wholesale B2B tariff. Under `ADR-0006` and `K8`, guest pricing is transparent (`B2B + fixed margin + VAT`) and never forces a discount below your wholesale floor. |
| **"Integrating OCPI or PnC will drain our engineering team."** | *"You may worry this pilot will turn into months of custom IT work before you see a single extra kWh."* | Standard OCPI 2.2.1 (bilateral or via existing hub per `ADR-0002` / `ADR-0005`) with zero custom protocol changes; ISO 15118-2 Plug&Charge (`K2`/`K3`) is optional for Phase 1. |
| **"Sharing live status exposes sensitive operational data."** | *"You might be concerned that live availability feeds will leak commercial utilization secrets to competitors."* | Live status (`CP-DATA-001`) is used solely for real-time driver routing and queue avoidance; any shared corridor analytics are aggregated, anonymized, and KVKK-compliant. |

---

## 2. Calibrated Questions

Use open-ended `"How"` and `"What"` questions to let the CPO shape a low-risk pilot:

1. **Peak congestion pain:** *"How are summer and holiday queues on the Istanbul–Bodrum corridor currently affecting driver sentiment and charger uptime across your sites?"*
2. **Additive demand boundary:** *"What safeguards would make it unmistakably clear that our corridor routing brings additive sessions rather than cannibalizing your direct-app customers?"*
3. **Under-utilized DC sites:** *"Which DC stations along the O-5, A2 (Soke–Didim–Milas), or A4 (Bodrum) segments have spare off-peak capacity you would most like to fill first?"*
4. **Channel and integration fit:** *"How would your technical team prefer to connect for a bounded 90-day pilot—via bilateral OCPI 2.2.1 or an existing roaming hub?"*
5. **Plug&Charge readiness:** *"What would need to be true on your ISO 15118-2 chargers and backend before testing Plug&Charge sessions (`K3`) alongside standard app/guest flows?"*
6. **Success criteria:** *"How will you measure at the end of a 90-day non-exclusive pilot whether continuing into commercial scale was worth your team's time?"*

---

## 3. Non-Cash Terms

The corridor pilot is structured around mutual non-cash value rather than upfront exclusivity fees:

### Data
- **Aggregated corridor telemetry:** Monthly anonymized corridor demand, queue wait-time (`KPI-1`), power-sharing derating (`KPI-6`), and fault/stale-status discrepancy reports (`CP-DATA-004`) aggregated at H3 resolution 8 (`CP-KPI-004`), strictly KVKK-compliant with zero personal driver data.
- **Reliability feedback loop:** Structured session-start failure classifications (e.g., handshake timeout, offline EVSE, tariff mismatch) returned to the CPO NOC to improve first-attempt charge success.

### Utilization
- **Off-peak and overflow routing:** Corridor planner (`CP-NAV`, `CP-IDLE`) actively diverts drivers away from saturated highway clusters toward participating CPO DC bays with available capacity across Main (M) and alternative families A1–A4 (`KPI-4` >= 20% alternative adoption during peak).
- **Incremental guest conversion:** Visiting and multi-brand EV drivers who do not hold the CPO's native app convert via transparent `AD_HOC_USER` guest flow (`KPI-5` >= 40%), raising kWh/bay/day without discounting direct tariffs.

### Marketing
- **Co-branded pilot visibility:** Participating CPO sites receive verified corridor-pilot partner badges, live reliability/power-availability tags, and explicit CPO brand attribution inside route cards and post-charge receipts.
- **Joint case-study option:** Optional co-authored post-pilot corridor utilization and queue-reduction summary (subject to prior written approval by both parties).

---

## 4. Non-Binding Pilot Letter of Intent (LOI) Template

> *Template for human-led commercial discussions. Bracketed fields (`[ ... ]`) are completed and reviewed by legal counsel and the human BizDev lead before signature.*

### Parties and Purpose
This non-binding Letter of Intent ("LOI") is entered into on `[YYYY-MM-DD]` between **`[Platform Operator Legal Name]`** ("Platform") and **`[CPO Legal Name]`** ("CPO") to establish a non-exclusive 90-day Corridor Pilot on the Istanbul–Bodrum corridor (`M` and alternative route families `A1–A4`).

### Corridor Pilot Scope
1. **Sites & Access (`K1`):** CPO designates `[N]` DC/AC charging locations (`[M]` EVSEs) along the Istanbul–Bodrum corridor (`[list or annex]`) for pilot visibility and session authorization.
2. **Technical Channel:** Integration via `[Bilateral OCPI 2.2.1 / Hubject OICP / Guest AD_HOC_USER]` with live status freshness <= 15 minutes (`CP-DATA-001`) and standard CDR settlement.
3. **Optional Plug&Charge (`K2`/`K3`):** Where CPO operates ISO 15118-2 capable chargers, parties may include a bounded PnC test cohort under mutual technical sign-off.
4. **Pricing & Customer Ownership:** CPO retains 100% ownership of its direct-app and RFID customer relationships and sets wholesale B2B tariffs. Platform applies transparent guest pricing (`ADR-0006`, `K8`) with full CPO brand attribution.

### Non-Cash Value Exchange
- **Data:** Platform provides monthly anonymized corridor demand, queue (`KPI-1`), power-sharing (`KPI-6`), and reliability reports (KVKK-compliant, zero driver PII).
- **Utilization:** Platform routes off-peak and congestion-diverted corridor traffic to participating CPO bays.
- **Marketing:** Co-branded corridor pilot placement and verified availability badges, with any external press or case study subject to prior written consent of both parties.

### Governance, KVKK, and Non-Binding Status
1. **Human Governance:** All commercial decisions, scope amendments, and binding agreements are negotiated and executed solely by authorized human representatives of each party.
2. **Data Protection (KVKK):** Both parties process operational telemetry in compliance with Turkish Law No. 6698 (KVKK); no driver personal data is transferred outside agreed lawful bases (`K4` / `TR-05`).
3. **Non-Binding & Non-Exclusive:** Except for confidentiality and KVKK compliance, this LOI creates no legally binding commercial obligation, exclusivity, or minimum cash commitment. Either party may withdraw upon `[14]` days' written notice.
4. **Path to Definitive Agreement:** Upon meeting mutually reviewed pilot metrics (`K1`–`K8`, `KPI-1`–`KPI-7`), parties may enter a definitive roaming/OCPI commercial agreement.

### Signatures (Human Representatives Only)

| Platform Representative | CPO Representative |
| :--- | :--- |
| Name & Title: `[Authorized Human Signatory]` | Name & Title: `[Authorized Human Signatory]` |
| Legal Entity: `[Platform Operator Legal Name]` | Legal Entity: `[CPO Legal Name]` |
| Date: `[YYYY-MM-DD]` | Date: `[YYYY-MM-DD]` |
| Signature: `___________________________` | Signature: `___________________________` |
