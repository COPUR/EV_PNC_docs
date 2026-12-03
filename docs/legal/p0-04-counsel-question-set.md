# P0-04: Consolidated Legal Counsel Question Set (Türkiye & EU Roaming)

> **Public-repository notice.** This document contains the consolidated, public-safe regulatory and legal question package prepared under **SEC-2 (`P0-04`)** so all legal questions go to outside counsel in **one single package rather than six separate emails**. Negotiation limits, the K6 commercial ceiling, counsel identity/contact details, third-party contract attachments, and private email cover drafts are intentionally excluded and remain in the Product Owner's private files (see [index](../index.md) and [go/no-go](../pilot/go-no-go.md)).

- **Card:** `SEC-2` / `[P0-04] Engage counsel and send one consolidated question set`
- **Status:** Draft ready for Product Owner review and dispatch (`counsel engagement & answers` = human / PO action)
- **Last updated:** 2026-12-03
- **Evidence labels:** **F** sourced fact · **K** PO input (to verify) · **I** inference · **U** unknown / pending primary legal verification

---

## 1. Engagement & Dispatch Tracking (Human / PO Action)

> **Rule:** Never fabricate engagement dates, dispatch proof, or legal answers. Update each row only with verified PO evidence.

| Milestone | Status | Date | Evidence / Reference | Owner |
|---|---|---|---|---|
| Consolidated question set drafted in `EV_PNC_docs` | Drafted (this document) | 2026-12-03 | `SEC-2` PR (`docs/legal/p0-04-counsel-question-set.md`) | Security / Compliance agent |
| External counsel selected and engaged | `bulunamadı` | `bulunamadı` | `bulunamadı` | Product Owner (human) |
| Private attachments bundled (GIREVE GTC 1.0.0, OPEN!/BOOST! licence, contract template V2.9, Hubject AUP) | `bulunamadı` | `bulunamadı` | `bulunamadı` | Product Owner (human) |
| Single consolidated package dispatched to counsel | `bulunamadı` | `bulunamadı` | `bulunamadı` | Product Owner (human) |
| Written legal opinion received and logged per TR item | `bulunamadı` | `bulunamadı` | `bulunamadı` | Product Owner + Counsel (human) |

---

## 2. Gate & Downstream Card Dependencies

```mermaid
flowchart LR
    P004["SEC-2 / P0-04<br/>Single Consolidated Counsel Package"] --> Q6493["Law 6493<br/>Money-Flow Model"]
    P004 --> TR01["TR-01 / SEC-6<br/>EPDK Resale vs. Agency"]
    P004 --> TR02["TR-02 / SEC-7<br/>EPDK 30-Day Roaming Notice"]
    P004 --> TR04["TR-04 / SEC-9<br/>TR Entity, EUR, VAT & Tax"]
    P004 --> TR05["TR-05 / SEC-10<br/>KVKK Art. 9 & GIREVE Art. 14"]
    P004 --> TR06["TR-06 / DEC-13<br/>B2C TL/kWh & 25% Tier Rule"]
    P004 --> TR23["TR-23 / SEC-11<br/>GIREVE & Hubject Contract Review"]

    Q6493 --> P005["P0-05 / ADR-001<br/>Money Flow Without Holding Funds"]
    Q6493 --> P311["SEC-15 / P3-11<br/>Receipt & e-Arşiv Invoicing"]
    TR01 --> K4["Gate K4 Legal<br/>(Blocks All Hub Contracts)"]
    TR01 --> ADR06["ADR-0006<br/>Guest Pricing / Fallback E"]
    TR05 --> K4
    TR05 --> K01["SEC-12 / K-01<br/>Legal Basis Matrix"]
    TR23 --> K4
    TR04 --> K7["Gate K7 Finance<br/>(Per Hub)"]
    TR06 --> K8["Gate K8 Price<br/>(ADR-0006 & Margin Cap)"]
```

---

## 3. Platform Operating Context for Counsel

The following factual summary frames all seven question blocks below (**F**: [purpose.md](../purpose.md), [rfp-v2.md](../rfp/rfp-v2.md), [ADR-0003](../adr/0003-plugcharge-port.md), [ADR-0005](../adr/0005-hub-sequencing.md), [ADR-0006](../adr/0006-guest-pricing.md), [consent-boundary-review.md](../../architecture/consent-boundary-review.md)):

1. **Neutral intermediary / eMSP role:** The platform is a software e-Mobility Service Provider (eMSP) and integration layer connecting drivers, Charge Point Operators (CPOs), roaming hubs, and payment service providers (PSPs). It does **not** own or operate EV charging stations (not a CPO) and does **not** intend to hold user funds or operate as a licensed payment / electronic money institution.
2. **Pilot geography & channels:** Türkiye-first corridor pilot (İstanbul–Bodrum corridor and alternative routes) combining bilateral OCPI 2.2.1/2.3.0 connections to licensed Turkish CPOs, Hubject (OICP 2.3 / OPCP, Germany) for roaming where applicable, GIREVE (PNCP pre-production only, France) for hub-managed ISO 15118-2 Plug&Charge certificates, and a guest one-time card flow (`AD_HOC_USER`). GIREVE roaming (`BOOST!`) and e-clearing.net are deferred to Phase 5 (Europe expansion).
3. **Payment & pricing posture:** Registered drivers authorize via Masterpass (or equivalent tokenized PSP) and ISO 15118 Plug&Charge; guest drivers pay per session with tokenized card + explicit KVKK consent. Under `ADR-0006` (conditional on `TR-01`), guest pricing converts B2B energy + non-energy components into a fixed `TL/kWh` price with a fixed margin and VAT; if resale is disallowed, **Fallback Option E (Agency model)** displays the CPO's own B2C `TL/kWh` price and earns a commission from the CPO.
4. **Personal data & consent posture:** The platform maintains its own KVKK consent/preference ledger and fail-closed roaming Policy Enforcement Point (`EV_PnC_Consent_` family). Roaming exchanges transmit `token UID`, `EMAID`, `session` metadata, and `CDR` records to EU hubs (Germany/France). Card PANs are never stored by the platform (PSP tokenization only).

---

## 4. Consolidated Question Package

### Block A — Payment Services & Money-Flow Model (Law No. 6493)
*Feeds: `SEC-2` (`P0-04`), `P0-05` (`ADR-001: money flow without holding funds`), `SEC-15` (`P3-11: Receipt and e-invoice responsibility`).*

Three candidate money-flow architectures are under comparison for `P0-05`:
- **Model 1 — Licensed PSP Marketplace / Split Settlement:** A TCMB-licensed PSP / payment facilitator acquires the driver's card payment and splits settlement directly into the CPO's bank account and the platform's commission/margin account; funds never pass through a platform-owned bank account.
- **Model 2 — CPO as Merchant of Record:** The CPO is the merchant of record with its own acquirer/PSP (or Masterpass merchant ID); the platform acts purely as technical/orchestration layer and invoices the CPO periodically for B2B service/intermediation fees.
- **Model 3 — Platform as Merchant of Record:** The platform acquires the driver payment as seller of the charging service and settles B2B payables to the CPO / roaming hub separately.

**Questions for counsel:**
1. **Q-6493-1 (Licensing boundary):** Under Law No. 6493 (*Ödeme ve Menkul Kıymet Mutabakat Sistemleri, Ödeme Hizmetleri ve Elektronik Para Kuruluşları Hakkında Kanun*) and TCMB secondary regulations, which of Models 1, 2, and 3 keep the platform strictly outside payment-institution (*ödeme kuruluşu*) and e-money-institution (*elektronik para kuruluşu*) licensing requirements? Specifically, does Model 1 (licensed PSP marketplace split with zero platform custody of CPO funds) satisfy the statutory technical-service-provider / commercial-agent boundary, or does it still trigger licensing risk?
2. **Q-6493-2 (Mandatory PSP & CPO clauses):** For the recommended non-custodial model(s), what mandatory flow-of-funds terms, settlement instructions, refund/chargeback allocation rules, and commercial-agent disclaimers must appear in the PSP agreement, CPO agreement, and driver Terms of Service?
3. **Q-6493-3 (Autonomous Plug&Charge & guest tokenized payments):** For ISO 15118 Plug&Charge background payments (where charging and settlement start automatically upon plugging in via stored Masterpass/PSP token, without interactive 3D Secure per session) and guest `AD_HOC_USER` pre-authorization/capture flows, are there specific Law 6493, BKM, or TCMB strong-customer-authentication (SCA) / recurring-mandate constraints in Türkiye?
4. **Q-6493-4 (Invoicing & e-Arşiv interaction — `P3-11`):** Under each of Models 1, 2, and 3, which legal entity is obligated under Turkish Tax Procedure Law (*VUK*) and e-Arşiv / e-Fatura rules to issue the B2C charging receipt/invoice to the driver, and how must the platform's margin or commission be invoiced?

---

### Block B — EPDK Charging-Service Regulation: Non-CPO eMSP Resale vs. Agency (`TR-01`)
*Feeds: `SEC-6` (`TR-01`), Gate `K4` (blocking all hub contracts), `ADR-0006` (`accepted, conditional on TR-01`).*

**Questions for counsel:**
1. **Q-TR01-1 (Resale without an EPDK licence):** Under Electricity Market Law No. 6446 and EPDK's *Şarj Hizmeti Yönetmeliği*, may a Turkish legal entity acting solely as a non-CPO eMSP — without holding an EPDK *şarj ağı işletmeci lisansı* — resell EV charging services to end-users at its own B2C price (`ADR-0006`: B2B tariff + fixed margin + VAT), whether the underlying EVSE is accessed via bilateral OCPI or via an EU roaming hub (Hubject/GIREVE)?
2. **Q-TR01-2 (Agency fallback — Option E):** If unlicensed resale is prohibited or presents material regulatory risk, is **Option E (Agency / Commission Model)** — where the driver sees and pays the licensed CPO's own published B2C `TL/kWh` price, the CPO remains the legal provider of the charging service, and the platform earns a B2B intermediation/referral commission from the CPO — fully permissible without an EPDK charging-network operator licence?
3. **Q-TR01-3 (Mandatory disclosures & contract posture):** Under whichever model is permissible (resale or agency), what mandatory disclosures must appear in the mobile app UI, receipts, and CPO agreements so the platform is not misclassified as an unlicensed charging-network operator or certificate holder?

---

### Block C — EPDK Roaming Agreement Notification (`TR-02`)
*Feeds: `SEC-7` (`TR-02`). Current understanding is from secondary sources (**U** — verify against primary text).*

**Questions for counsel:**
1. **Q-TR02-1 (Scope of 30-day notification rule):** Verify from the primary text of the *Şarj Hizmeti Yönetmeliği* and EPDK Board decisions whether roaming/interoperability agreements involving Turkish licensed CPOs must be notified to EPDK within **30 days**. Specifically clarify whether this requirement applies to:
   - (a) Bilateral OCPI agreements between a non-CPO eMSP and a licensed Turkish CPO;
   - (b) Hub-mediated connections (e.g., reaching a Turkish CPO such as ZES through Hubject OICP) where no direct bilateral contract is executed between the eMSP and CPO.
2. **Q-TR02-2 (Responsible party, procedure & sanctions):** If notification applies, who holds the statutory filing obligation (the licensed CPO, the non-CPO eMSP, or both), what documentation/deadlines govern the filing, and what administrative sanctions apply for non-compliance?

---

### Block D — Turkish B2C Charging Price & Tier-Limit Rules (`TR-06`)
*Feeds: `DEC-13` (`TR-06`), `ADR-0006`, Gate `K8`, `CP-PRICE-001`, `CP-PRICE-002`. Current rule summary is from secondary sources including a referenced 2026-03-23 amendment (**U** — verify primary text).*

**Questions for counsel:**
1. **Q-TR06-1 (TL/kWh-only pricing & folding non-energy fees):** Confirm from primary EPDK regulations whether B2C charging tariffs in Türkiye must be quoted strictly in **TL/kWh only**, prohibiting separate start, connection, or session fees. If an EU hub delivers B2B tariffs containing time, parking, or session fees (Hubject NGP / GIREVE B2B Regular), is folding those non-energy components into a single upfront fixed `TL/kWh` price using a reference session profile (`ADR-0006`) lawful?
2. **Q-TR06-2 (Price-tier / 25% differential cap & idle fees):** Verify the exact statutory rule behind the reported **~25% price-tier limit** (platform currently enforces a defensive `<= 20%` margin cap in `CP-PRICE-002` until confirmed): what exact percentage cap applies, what baseline is it compared against (CPO's published B2C price, loyalty vs. guest tariff, AC vs. DC), and are post-charging occupancy/idle fees (`CP-IDLE-003`) legally permitted as a distinct charge?
3. **Q-TR06-3 (FX rate fixing at session start):** Where a B2B hub tariff is denominated in EUR, is locking the daily FX rate (TCMB or PSP rate) at session start so the driver's pre-session `TL/kWh` display matches the final CDR total compliant with EPDK pricing transparency and Consumer Protection Law No. 6502?

---

### Block E — Contracting Entity, EUR Invoicing & Cross-Border Tax (`TR-04`)
*Feeds: `SEC-9` (`TR-04`), Gate `K7` (per hub).*

**Questions for counsel (with tax advisor coordination where appropriate):**
1. **Q-TR04-1 (EUR contracts by a Turkish entity):** May a Turkish-incorporated legal entity enter into EUR-denominated hub service and roaming contracts with EU entities (Hubject GmbH in Germany; GIREVE SAS in France) without breaching Decree No. 32 (*32 Sayılı Karar*) and Communiqué 2008-32/34 restrictions on foreign-currency contracts?
2. **Q-TR04-2 (VAT reverse charge, withholding & stamp tax):** For EUR invoices received from Germany (Hubject) and France (GIREVE) covering hub onboarding/SaaS fees, per-session roaming fees, Plug&Charge certificate/PKI fees, and B2B energy settlement pass-throughs, clarify:
   - Reverse-charge VAT (*KDV-2 / sorumlu sıfatıyla KDV*) applicability;
   - Corporate withholding tax (*kurumlar vergisi stopajı*) treatment under the Türkiye–Germany and Türkiye–France Double Taxation Treaties (including required residency certificates);
   - Stamp tax (*damga vergisi*) exposure on cross-border framework agreements and digital acceptance.
3. **Q-TR04-3 (FX payment route):** Are there any regulatory obstacles to settling EUR hub invoices via a Turkish corporate SEPA/SWIFT EUR account while collecting driver charges in TRY domestically?

---

### Block F — KVKK Cross-Border Data Transfers & Consent Architecture (`TR-05`)
*Feeds: `SEC-10` (`TR-05`), Gate `K4` (blocking all hub contracts), `SEC-12` (`K-01`), `SEC-5` (`P0-17`), `CP-KPI-004`, `architecture/consent-boundary-review.md` §9.*

**Questions for counsel:**
1. **Q-TR05-1 (Standard Contractual Clauses vs. explicit consent under KVKK Art. 9):** For systematic, recurring cross-border transfers of driver/session identifiers (`token UID`, `EMAID`, `session` timestamps/location, `CDR` records) to roaming/PnC hubs in Germany (Hubject) and France (GIREVE), confirm that **KVKK Standard Contractual Clauses (*Standart Sözleşme*)** under amended Law No. 6698 Article 9 are required (as explicit consent under Art. 9/6 covers only incidental/non-repetitive transfers), and confirm the **5-business-day notification obligation** to the Personal Data Protection Authority (KVKK) after execution.
2. **Q-TR05-2 (GIREVE GTC Art. 14 & Hubject DPA alignment):** Confirm what specific addendum or exception wording must be negotiated for **GIREVE GTC Article 14** (and Hubject's standard DPA/GTC) so that KVKK Standard Contractual Clauses can be validly executed without conflicting with hub standard terms.
3. **Q-TR05-3 (Location traces, EU tourists & future e-Devlet MCS):** Confirm the lawful KVKK/GDPR basis and data-controller/processor roles for:
   - (a) EU-resident tourists charging in Türkiye via guest flow or future roaming;
   - (b) Pseudonymized corridor location traces retained for **90 days at cell level** for route planning and KPI measurement (`CP-KPI-004`);
   - (c) Future integration with an e-Devlet Mobility Consent Service (MCS): to what extent can an MCS-signed consent artifact satisfy our statutory controller proof obligation (`architecture/consent-boundary-review.md` §9)?
4. **Q-TR05-4 (VERBIS & erasure compliance):** Confirm whether VERBIS registration is required at pilot launch, and validate whether cryptographic key/mapping deletion plus Kafka log-compaction tombstones within a bounded lag (`SEC-1` / `X-09`) satisfies KVKK erasure/anonymization obligations.

---

### Block G — Hub Standard Contracts & AUP Legal Review (`TR-23`, with `TR-27` context)
*Feeds: `SEC-11` (`TR-23`), Gate `K4`, `ADR-0005`, `SEC-17` (`TR-27`). Private contract PDFs are attached by the PO off-repo.*

**Documents to be attached by PO when sending this package:**
- GIREVE General Terms and Conditions (GTC) v1.0.0
- GIREVE OPEN! / BOOST! licence terms & PNCP terms
- GIREVE Contract Template V2.9
- Hubject Acceptable Use Policy (AUP) & OICP/OPCP standard terms (once obtained)

**Questions for counsel:**
1. **Q-TR23-1 (Management summary in Turkish):** Provide a concise Turkish executive summary of material obligations, financial commitments, governing law, and dispute-resolution clauses across GIREVE GTC 1.0.0, OPEN!/BOOST! licence, Contract Template V2.9, and Hubject AUP.
2. **Q-TR23-2 (Liability caps, indemnities & termination fees):** Itemize all liability caps, unlimited-liability carve-outs, SLA disclaimers, minimum-term lock-ins, auto-renewal windows, and early-termination penalties.
3. **Q-TR23-3 (Standalone PNCP & multi-brand / "no replication" clauses):**
   - Check whether GIREVE contract wording permits contracting **PNCP standalone** without a **BOOST!** roaming licence (see `ADR-0005`);
   - Review the **Hubject AUP "no replication" / sub-EMP / hub-provider** restriction to identify what written approval is required before onboarding a second eMSP brand or tenant onto our platform (`SEC-17` / `TR-27`).
4. **Q-TR23-4 (Pre-signature redlines for Gate K4):** List every clause that is a **blocker** under Turkish law (including GIREVE GTC Art. 14 / KVKK Art. 9 conflicts) and propose minimal redline wording for negotiation prior to the `2026-12-07` go/no-go gate.

---

## 5. Consolidated Response Register (Per TR Item)

| Block | Topic / ID | Target Card | Gate / ADR Impact | Dispatch Status | Counsel Answer Status | Evidence Link |
|---|---|---|---|---|---|---|
| A | Law 6493 payment services & money flow | `P0-05`, `P3-11` | `ADR-001` (money flow) | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| B | EPDK non-CPO eMSP resale vs. agency (`TR-01`) | `SEC-6` | **K4 (blocker)**, `ADR-0006` | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| C | EPDK 30-day roaming notification (`TR-02`) | `SEC-7` | Roaming compliance | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| D | B2C `TL/kWh` & 25% tier-limit rule (`TR-06`) | `DEC-13` | **K8**, `ADR-0006` | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| E | Turkish entity, EUR invoicing & tax (`TR-04`) | `SEC-9` | **K7 (per hub)** | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| F | KVKK Art. 9 transfers & GIREVE Art. 14 (`TR-05`) | `SEC-10`, `K-01` | **K4 (blocker)** | `bulunamadı` | `bulunamadı` | `bulunamadı` |
| G | GIREVE GTC/V2.9 & Hubject AUP review (`TR-23`) | `SEC-11`, `SEC-17` | **K4 (blocker)** | `bulunamadı` | `bulunamadı` | `bulunamadı` |

---

## 6. Sources Referenced

- [Proje Amacı](../purpose.md) (**F**)
- [RFP v2.1](../rfp/rfp-v2.md) (**F**)
- [ADR-0003: Plug&Charge port](../adr/0003-plugcharge-port.md) (**F**)
- [ADR-0005: Hub sequencing](../adr/0005-hub-sequencing.md) (**F**)
- [ADR-0006: Guest pricing](../adr/0006-guest-pricing.md) (**F**, conditional on `TR-01`)
- [Corridor pilot requirements](../pilot/spec.md) (`CP-PRICE-001/002`, `CP-KPI-004`) (**F**)
- [Go/no-go criteria](../pilot/go-no-go.md) (`K4`, `K7`, `K8`) (**F**)
- [Consent boundary review](../../architecture/consent-boundary-review.md) (§9 open legal question on MCS & `TR-05`) (**F/I**)
- Kaneo cards: `SEC-2` (`P0-04`), `SEC-6` (`TR-01`), `SEC-7` (`TR-02`), `SEC-9` (`TR-04`), `SEC-10` (`TR-05`), `SEC-11` (`TR-23`), `SEC-12` (`K-01`), `SEC-15` (`P3-11`), `SEC-17` (`TR-27`), `DEC-13` (`TR-06`), `P0-05` (`ADR-001`) (**F**)
