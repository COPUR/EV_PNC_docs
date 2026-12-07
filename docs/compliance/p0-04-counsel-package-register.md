# P0-04: Consolidated Legal Counsel Package Scope & Gate K4 Register

**Card:** `SEC-2` (`[P0-04] Engage counsel and send one consolidated question set`) · **Epic:** E1 Legal, compliance and consent · **Gate:** **K4** (blocking all hub contracts; [go-no-go.md](../pilot/go-no-go.md)) · **Last updated:** 2026-12-07

> **Public repository note.** Per [docs/index.md](../index.md), negotiation material, e-mail drafts, full legal question sets, counsel contact/engagement documents, third-party contract attachments, and the K6 commercial ceiling are intentionally **not** published in this public repository; they stay in the Product Owner's private files. This document records the **public-safe consolidated package scope manifest, dependency map, single-dispatch completeness rules, and evidence register** for `SEC-2` (`P0-04`). Every claim below carries a label: **F** (sourced fact), **K** (product owner input to verify), **I** (inference), or **U** (unknown / pending external counsel reply).

## 1. Purpose and Gate Impact

- **Blocking gate criterion (F):** In [go-no-go.md](../pilot/go-no-go.md), **K4** (`Hukuk`) is a blocking criterion for **all** roaming hub contracts (`TR-01`, `TR-05`, `GIREVE GTC Art. 14`). Under Decision Rule 1 of `go-no-go.md`, if K4 fails or remains unknown (`U`) at the 2026-12-07 gate, no hub contract may be signed and engineering continues on mock hubs. If K4 fails solely on unlicensed resale (`TR-01`), Decision 3 falls back to **Option E (Agency model)** ([ADR-0006](../adr/0006-guest-pricing.md)) and K4 is re-evaluated.
- **Single-package consolidation rule (F):** Per `SEC-2` (`P0-04`) acceptance criteria, all seven regulatory and contractual topics — **Law 6493** (payments / money-flow model) plus **`TR-01`, `TR-02`, `TR-04`, `TR-05`, `TR-06`, and `TR-23`** — MUST be bundled into **one consolidated package** dispatched to external counsel rather than six separate e-mails.
- **Human / PO ownership boundary (F):** Engaging outside counsel, authoring/approving the private legal question prose and cover e-mail, bundling third-party contract PDFs, dispatching the single package, and recording written legal opinions are **human / Product Owner actions**. No engagement date, dispatch reference, or legal conclusion may be recorded until verified PO evidence exists.

## 2. Gate and Downstream Dependency Map

```mermaid
flowchart LR
    P004["SEC-2 / P0-04<br/>One Consolidated Counsel Package"] --> Q6493["LAW-6493<br/>Payment Services & Money Flow"]
    P004 --> TR01["TR-01 / SEC-6<br/>EPDK Resale vs. Agency"]
    P004 --> TR02["TR-02 / SEC-7<br/>EPDK 30-Day Roaming Notice"]
    P004 --> TR04["TR-04 / SEC-9<br/>TR Entity, EUR, VAT & Tax"]
    P004 --> TR05["TR-05 / SEC-10<br/>KVKK Art. 9 & GIREVE Art. 14"]
    P004 --> TR06["TR-06 / DEC-13<br/>B2C TL/kWh & 25% Tier Rule"]
    P004 --> TR23["TR-23 / SEC-11<br/>Hub Contracts & AUP Review"]

    Q6493 --> P005["PLT-12 / P0-05<br/>Payments Money-Flow ADR"]
    Q6493 --> P311["SEC-15 / P3-11<br/>Receipt & e-Invoice Issuer"]
    TR01 --> K4["Gate K4 Legal<br/>(Blocks All Hub Contracts)"]
    TR01 --> ADR06["ADR-0006<br/>Guest Pricing / Fallback E"]
    TR05 --> K4
    TR05 --> K01["SEC-12 / K-01<br/>Legal Basis Matrix"]
    TR23 --> K4
    TR04 --> K7["Gate K7 Finance<br/>(Per Hub)"]
    TR06 --> K8["Gate K8 Price<br/>(ADR-0006 & Margin Cap)"]
```

> **ADR numbering note (F):** In Kaneo, card `PLT-12` carries the title `[P0-05] ADR-001: money flow without holding funds` (payments-domain ADR). That is distinct from [ADR-0001: Translate at the edge](../adr/0001-translate-at-the-edge.md) in this repository.

## 3. Consolidated Package Scope Manifest (7 Mandatory Blocks)

The private legal question set prepared and held by the Product Owner MUST cover all seven mandatory blocks below in a **single consolidated package**:

| Topic ID | Public-Safe Scope Summary (From Repository Sources) | Target Cards | Gate / ADR Impact | Private PO Inputs / Attachments (Off-Repo) | Label |
|---|---|---|---|---|---|
| `LAW-6493` | Law No. 6493 (payment services / TCMB boundary) for candidate non-custodial money-flow models (licensed PSP split settlement vs. CPO merchant-of-record vs. platform merchant-of-record), background Plug&Charge / guest tokenized card flows, and B2C receipt/e-invoice (`e-Arşiv` / `e-Fatura`) issuer responsibility. | `PLT-12` (`P0-05`), `SEC-15` (`P3-11`) | Payments money-flow ADR, `P3-11` | Private Law 6493 question text; candidate PSP flow diagram | **F / U** |
| `TR-01` | Electricity Market Law No. 6446 & EPDK *Şarj Hizmeti Yönetmeliği*: whether a non-CPO eMSP without an EPDK operator licence may resell EV charging at its own B2C price (`ADR-0006`, bilateral OCPI or hub roaming), and validation of **Fallback Option E (Agency / commission model)** where the CPO's published `TL/kWh` price is shown. | `SEC-6` | **Gate K4 (blocker)**, [ADR-0006](../adr/0006-guest-pricing.md) | Private `TR-01` legal questions | **F / U** |
| `TR-02` | Primary-text verification of the EPDK 30-day roaming/interoperability agreement notification rule for bilateral OCPI agreements and hub-mediated CPO connections (e.g., ZES via Hubject OICP). Current understanding is secondary-source only (**U**). | `SEC-7` | Roaming compliance | Private `TR-02` legal questions | **U** |
| `TR-04` | Turkish legal entity contracting with EU hubs (Hubject GmbH, Germany; GIREVE SAS, France), EUR invoice currency, SEPA/SWIFT EUR payment route, reverse-charge VAT (`KDV-2`), and corporate withholding / stamp tax review. | `SEC-9` | **Gate K7 (per hub)** | Private `TR-04` legal/tax questions | **F / U** |
| `TR-05` | KVKK Law No. 6698 Art. 9 transfer basis for recurring cross-border transfers (`token UID`, `EMAID`, sessions, `CDRs`) to Germany and France (Standard Contractual Clauses + 5-business-day KVKK notice vs. incidental explicit consent), `GIREVE GTC Art. 14` alignment, retention/reduction of location traces to H3 resolution 8 **after 90 days** (`CP-KPI-004`, [ADR-0013](../architecture/kafka-backend/adr/0013-personal-data-on-the-log.md)), Kafka tombstone erasure lag (`X-09`), and future e-Devlet MCS controller-proof scope (`architecture/consent-boundary-review.md` §9). | `SEC-10`, `SEC-12` (`K-01`) | **Gate K4 (blocker)**, `K-01`, `ADR-0013` | Private `TR-05` legal questions; draft hub DPAs | **F / U** |
| `TR-06` | Primary-text confirmation of Turkish B2C `TL/kWh`-only charging price rules (no start/connection fee), folding B2B hub non-energy components into a fixed upfront `TL/kWh` rate (`ADR-0006`, `CP-PRICE-001`), occupancy/idle fee display (`CP-IDLE-003`), and the ~25% price-tier limit (platform defensively enforces `<= 20%` margin cap in `CP-PRICE-002` until verified; secondary source **U**). | `DEC-13` | **Gate K8**, [ADR-0006](../adr/0006-guest-pricing.md) | Private `TR-06` legal questions | **F / U** |
| `TR-23` | Legal review of hub standard contracts and acceptable use policies: **GIREVE GTC 1.0.0**, **OPEN!/BOOST! licence** (including standalone PNCP availability per [ADR-0005](../adr/0005-hub-sequencing.md)), **Contract Template V2.9**, and **Hubject AUP** (including multi-brand / sub-EMP constraints for `SEC-17` / `TR-27`). | `SEC-11`, `SEC-17` (`TR-27`) | **Gate K4 (blocker)**, [ADR-0005](../adr/0005-hub-sequencing.md) | Private `TR-23` questions + PO-held PDFs (GIREVE GTC 1.0.0, OPEN!/BOOST!, V2.9, Hubject AUP) | **F / U** |

> **Related non-gate vehicle-integration note (F):** [01-oem-interface-analysis.md](../architecture/vehicle-integration/01-oem-interface-analysis.md) §7 lists OEM/KVKK flags (`L1..L10`, card `VH-01`) referencing `P0-04` and `TR-05` (e.g., FSEK 5846 decompilation limits and Tesla EMEA transfer basis). Whether to include `VH-01` flags in the initial pilot-gate package or handle them separately is a Product Owner scope choice; they are tracked separately from the seven mandatory `SEC-2` pilot-gate blocks above.

## 4. Single-Package Dispatch and Evidence Register

The canonical machine-checked register lives in [p0-04-evidence.csv](p0-04-evidence.csv). All human/PO milestones remain `pending` (`U`) until verified external evidence exists:

| Topic ID | Target Cards | Gate Impact | Package ID | Dispatch Status | Answer Status | Label | Evidence Ref | Owner |
|---|---|---|---|---|---|---|---|---|
| `LAW-6493` | `PLT-12` (`P0-05`), `SEC-15` | Payments money-flow ADR, `P3-11` | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-01` | `SEC-6` | **K4 (blocker)**, `ADR-0006` | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-02` | `SEC-7` | Roaming compliance | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-04` | `SEC-9` | **K7 (per hub)** | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-05` | `SEC-10`, `SEC-12` | **K4 (blocker)**, `K-01` | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-06` | `DEC-13` | **K8**, `ADR-0006` | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |
| `TR-23` | `SEC-11`, `SEC-17` | **K4 (blocker)**, `ADR-0005` | *(unset)* | `pending` | `pending` | **U** | `none` | PO + Counsel (human) |

### Closure Rules (Zero-Fabrication & Single-Package Gate)

1. **Complete 7-block set:** [p0-04-evidence.csv](p0-04-evidence.csv) MUST contain each of the seven canonical `topic_id` values (`LAW-6493`, `TR-01`, `TR-02`, `TR-04`, `TR-05`, `TR-06`, `TR-23`) exactly once; unknown or duplicate rows fail validation.
2. **One consolidated package (not six e-mails):** Every row marked `dispatched` or `answered` MUST carry a non-empty `package_id`, and all dispatched/answered rows MUST share the **exact same `package_id`**. Splitting topics across multiple distinct `package_id` values fails validation.
3. **Zero-fabrication & public-repo privacy rules:**
   - Any row labelled `F` MUST provide a non-empty `evidence_ref` (not a placeholder such as `none`, `N/A`, `TBD`, `-`, or `pending`) pointing to the Product Owner's private archive/ticket reference.
   - Rows with both `dispatch_status=pending` and `answer_status=pending` MUST NOT claim `evidence_label=F`.
   - `evidence_ref` and `owner` MUST NOT contain e-mail addresses (`@` / `mailto:`), enforcing the public-repository disclosure boundary (private e-mails, counsel contacts, and privileged legal memos stay off-repo).
   - `dispatch_status=dispatched` requires a non-empty `package_id`, `evidence_label=F`, and a valid `evidence_ref`.
   - `answer_status=answered` requires `dispatch_status=dispatched`, `evidence_label=F`, and a valid `evidence_ref`.
   - `updated_date` MUST be a valid `YYYY-MM-DD` date.
4. **Gate K4 legal readiness (`--require-k4`):** Passes only when all seven blocks have been dispatched under one shared `package_id` (`evidence_label=F`) **and** all three Gate K4-blocking topics (`TR-01`, `TR-05`, `TR-23`) have `answer_status=answered` with `evidence_label=F`.
5. **Full `P0-04` closure readiness (`--require-all`):** Passes only when all seven blocks are both `dispatched` and `answered` under one shared `package_id` with `evidence_label=F`.

## 5. Automated Verification

The Go 1.27 package `tools/internal/counselpkg` and CLI `tools/cmd/counselpkg-check` validate the 7-topic completeness invariant, single-package consolidation rule, zero-fabrication rules, and Gate K4 / full `P0-04` readiness against [p0-04-evidence.csv](p0-04-evidence.csv):

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/counselpkg ./cmd/counselpkg-check
go run ./cmd/counselpkg-check ../docs/compliance/p0-04-evidence.csv --strict
```

Pass `--require-k4` (or `--require-all`) when checking whether Gate K4 legal evidence (or all seven `P0-04` blocks) are ready to close (expected to fail while counsel engagement and opinions remain `pending`).

## 6. Sources

- [docs/index.md](../index.md) — Public repository disclosure boundary and `F`/`K`/`I`/`U` conventions (**F**)
- [docs/purpose.md](../purpose.md) — Platform purpose and neutral eMSP scope (**F**)
- [docs/rfp/rfp-v2.md](../rfp/rfp-v2.md) — RFP v2.1 (**F**)
- [docs/adr/0001-translate-at-the-edge.md](../adr/0001-translate-at-the-edge.md) — `EV_PNC_docs` ADR-0001 (distinct from Kaneo `P0-05`) (**F**)
- [docs/adr/0003-plugcharge-port.md](../adr/0003-plugcharge-port.md) — Plug&Charge managed hub port (**F**)
- [docs/adr/0005-hub-sequencing.md](../adr/0005-hub-sequencing.md) — Asymmetric hub sequencing & standalone PNCP question (**F**)
- [docs/adr/0006-guest-pricing.md](../adr/0006-guest-pricing.md) — Guest pricing formula & Fallback Option E (conditional on `TR-01`) (**F**)
- [docs/pilot/spec.md](../pilot/spec.md) — Corridor pilot requirements (`CP-PRICE-001/002`, `CP-IDLE-003`, `CP-KPI-004`) (**F**)
- [docs/pilot/go-no-go.md](../pilot/go-no-go.md) — Gate criteria `K4`, `K7`, `K8` and Decision Rule 1 (**F**)
- [docs/architecture/kafka-backend/adr/0013-personal-data-on-the-log.md](../architecture/kafka-backend/adr/0013-personal-data-on-the-log.md) — Personal data on Kafka, H3 res-8 reduction after 90 days, KVKK Art. 7/9/12 (**F**)
- [docs/architecture/vehicle-integration/01-oem-interface-analysis.md](../architecture/vehicle-integration/01-oem-interface-analysis.md) — §7 Legal & KVKK flags (`L1..L10`, `VH-01`) (**F**)
- `architecture/consent-boundary-review.md` (repository root) — §9 open legal question on e-Devlet MCS controller proof & `TR-05` (**F / I**)
- Kaneo cards: `SEC-2` (`P0-04`), `SEC-6` (`TR-01`), `SEC-7` (`TR-02`), `SEC-9` (`TR-04`), `SEC-10` (`TR-05`), `SEC-11` (`TR-23`), `SEC-12` (`K-01`), `SEC-15` (`P3-11`), `SEC-17` (`TR-27`), `DEC-13` (`TR-06`), `PLT-12` (`P0-05`) (**F**)
