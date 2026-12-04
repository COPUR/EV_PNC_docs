# TR-03: Türkiye Country Code, Provider ID (OCPI Party ID) and EMAID Prefix

**Card:** `SEC-8` (`[TR-03]`) · **Epic:** E1 Legal, compliance and consent · **Gate:** **K5** ([go-no-go.md](../pilot/go-no-go.md)) · **Last updated:** 2026-12-04

> **Public repository note.** Per [docs/index.md](../index.md), negotiation material, external e-mail drafts, and private legal question sets are intentionally not published in this repository; they remain in the product owner's private files. Every claim below carries a label: **F** (sourced fact), **K** (product owner input to verify), **I** (inference), or **U** (unknown / pending external response).

## 1. Purpose and Gate Impact

- **Blocking gate criterion (F):** In [go-no-go.md](../pilot/go-no-go.md), **K5** (`TR provider ID ve EMAID öneki (TR-03)`) is a blocking criterion for **all** roaming hub contracts. Under Decision Rule 1 of `go-no-go.md`, if K5 fails or remains unknown (`U`) at the 2026-12-07 gate, no hub contract may be signed and engineering continues on mock hubs.
- **Plug&Charge dependency (F):** Per [ADR-0003](../adr/0003-plugcharge-port.md), the ISO 15118-2 EMAID prefix depends on the TR provider ID (`TR-03`), and Hubject OPCP requires the EMAID prefix to be registered before onboarding (`OPCP 04_authentication.md`).
- **Downstream cards blocked by `SEC-8` (F):**
  - `TR-12`: Plug&Charge activation follow-through (`ADR-0003`: PCID capture flow TR/EN/DE, register EMAID prefix).
  - `H-13`: eMAID generator, eMAID authorize mapping, and the ISO 15118-2-only gate.

## 2. Canonical Identifier Specification

A single verified **ISO 3166-1 alpha-2 country code (`TR`)** paired with one **3-character alphanumeric provider code (`<PID>`)** derives the identifiers used across OCPI, OICP, and ISO 15118-2 Plug&Charge:

| Protocol / Standard | Field | Format Rule | Canonical Derivation (`TR` + `<PID>`) | Label |
|---|---|---|---|---|
| ISO 3166-1 alpha-2 | Country code | `^TR$` (2 uppercase ASCII letters for Türkiye) | `TR` | **F** |
| OCPI 2.2.1 / 2.3.0 | `country_code` + `party_id` | `country_code`: `^[A-Z]{2}$`, `party_id`: `^[A-Z0-9]{3}$` | `country_code="TR"`, `party_id="<PID>"` | **F** |
| Hubject OICP 2.3 | `ProviderID` | `<CC>-<PID>` (or `<CC>*<PID>` separator variant; 3 alphanumeric chars) | `TR-<PID>` | **F** |
| ISO 15118-2 Annex H / DIN SPEC 91286 | EMAID prefix | `<CC><PID>` (5-char compact) or `<CC>-<PID>` (hyphenated) | `TR<PID>` / `TR-<PID>` | **F** |
| ISO 15118-2 Annex H | Full EMAID (owned by `H-13`) | `<CC>[-]<PID>[-]<9-char eMAInstance>[[-]<CheckDigit>]` (14 or 15 compact chars) | `TR<PID><9-char>[<1-char>]` | **F** |

### Candidate Selection Guardrails

1. **Strict character set (F):** `<PID>` MUST be 3 uppercase ASCII alphanumeric characters (`^[A-Z0-9]{3}$`) with no whitespace, hyphens, or Turkish diacritics (`Ç, Ğ, İ, Ö, Ş, Ü`).
2. **Visual ambiguity avoidance (I):** Prefer candidates without visually ambiguous pairs (`0`/`O`, `1`/`I`) to reduce manual transcription errors in support, contracts, and certificate registration.
3. **Collision avoidance (F / I):** Candidates MUST NOT collide with existing Turkish operators already active on roaming hubs (for example, ZES is recorded as active on Hubject in [ADR-0005](../adr/0005-hub-sequencing.md)) or with any code reserved by an IDRO (Identification Registration Organization).
4. **Single source of truth (I):** The exact same `<PID>` MUST be confirmed across the issuing authority/IDRO, Hubject (`OICP ProviderID` / `OPCP EMAID prefix`), and GIREVE (`OCPI party_id` / `PNCP EMAID prefix`) before Gate K5 can be marked passing.

## 3. Registration and Verification Workflow

The workflow directly mirrors the three acceptance criteria of `SEC-8` (`[TR-03]`):

```mermaid
flowchart TD
    Start["Start: SEC-8 / TR-03<br/>Select 2-3 TR + 3-char candidates"] --> AC1A["AC-1a: Query EPDK<br/>Does a national TR eMSP/OCPI/EMAID ID scheme exist?"]
    AC1A -->|"Yes (written confirmation)"| RegEPDK["Register TR + PID under EPDK national scheme"]
    AC1A -->|"No / None exists"| AC1B["AC-1b: Query EVRoaming Foundation / eMI3 IDRO list<br/>Check if a TR IDRO exists or can register TR + PID"]
    AC1B -->|"IDRO available"| RegIDRO["Register TR + PID via designated IDRO"]
    AC1B -->|"No TR IDRO exists"| AC3["AC-3: Request GIREVE issuance fallback<br/>Ask GIREVE to issue TR + 3-char eMSP ID & EMAID prefix"]

    RegEPDK --> AC2["AC-2: Hubject uniqueness check<br/>Verify TR + 3-char uniqueness in OICP & OPCP"]
    RegIDRO --> AC2
    AC3 --> AC2

    AC2 -->|"Collision found"| PickAlt["Select next candidate<br/>Re-run registration & uniqueness check"]
    PickAlt --> AC2
    AC2 -->|"Unique (written confirmation)"| Align{"Same TR + PID confirmed<br/>across authority & hubs?"}

    Align -->|"Yes (F evidence recorded)"| K5Pass["Gate K5: PASS<br/>Unblocks TR-12 and H-13"]
    Align -->|"No / Pending reply (U)"| K5Hold["Gate K5: RED / UNKNOWN<br/>No hub contract signed (go-no-go Rule 1)"]
```

## 4. Gate K5 Acceptance Criteria and Evidence Register

External regulatory and commercial inquiries (EPDK, EVRoaming Foundation, Hubject, GIREVE) require product owner / legal execution and **cannot** be sent or confirmed autonomously. Current status is tracked in machine-readable form in [tr-03-evidence.csv](tr-03-evidence.csv).

| Check ID | Acceptance Criterion | Counterparty / Authority | Required Written Evidence to Close | Owner | Status (2026-12-03) | Label |
|---|---|---|---|---|---|---|
| `AC-1-EPDK` | EPDK asked whether a national scheme exists | EPDK (Enerji Piyasası Düzenleme Kurumu) | Written reply confirming whether a national TR eMSP / OCPI `party_id` / EMAID `ProviderID` scheme exists (note: EPDK is currently only a candidate for future Wave 3 `C2` TR ID registry per `architecture/repo-plan-v2.md`) | PO / Legal | `pending` — no written reply received | **U** |
| `AC-1-EVROAMING` | Else EVRoaming Foundation queried | EVRoaming Foundation / eMI3 IDRO registry | Written reply confirming whether a TR IDRO exists or providing registration instructions for `TR` + 3-char `party_id` | PO / Compliance | `pending` — no written reply received | **U** |
| `AC-2-HUBJECT` | Hubject uniqueness check (`TR` + 3 characters) | Hubject (`OICP 2.3` / `OPCP`, `go-no-go.md` Hubject question 5) | Written confirmation from Hubject that the selected `TR-<PID>` / `TR<PID>` is unique and available for OICP `ProviderID` and OPCP EMAID prefix registration | PO / BD | `pending` — no written reply received | **U** |
| `AC-3-GIREVE` | GIREVE asked to issue one if none exists | GIREVE (`IOP` / `PNCP` accredited IDRO) | Written confirmation of fallback `TR` + 3-char provider ID / EMAID prefix issuance (or alignment with IDRO-issued code) for PNCP pre-production | PO / BD | `pending` — no written reply received | **U** |

### Closure Rules (Zero-Fabrication Gate)

1. Any row in [tr-03-evidence.csv](tr-03-evidence.csv) labelled `F` (sourced fact) MUST provide a non-empty `evidence_ref` (not `none`) pointing to the private archive/ticket reference (without publishing private e-mail bodies or personal data), and only the four canonical `check_id` values are accepted. A row may only be moved to `confirmed` when a dated written reply exists (`evidence_label=F`) with a valid `TR` + 3-character `candidate_party_id`.
2. **Gate K5 passes** only when:
   - At least one issuing/registry check (`AC-1-EPDK`, `AC-1-EVROAMING`, or fallback `AC-3-GIREVE`) is `confirmed` with label `F`, **and**
   - `AC-2-HUBJECT` uniqueness check is `confirmed` with label `F`, **and**
   - Every `confirmed` check specifies the exact same valid `TR` + 3-character `party_id`.

## 5. Automated Verification

The Go 1.27 package `tools/internal/providerid` and CLI `tools/cmd/providerid-check` enforce the format rules, derived OCPI/OICP/EMAID prefix invariants, EMAID prefix matching (for downstream `H-13` / `TR-12`), and the K5 evidence CSV integrity checks (including rejecting fabricated confirmations and unsourced `F` claims):

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/providerid ./cmd/providerid-check
go run ./cmd/providerid-check ../docs/compliance/tr-03-evidence.csv --strict
```

Pass `--require-k5` to `providerid-check` when verifying that Gate K5 itself is ready to pass (expected to fail while external replies are `pending`).

## 6. Sources

- [docs/pilot/go-no-go.md](../pilot/go-no-go.md) — Gate K5 definition and Decision Rule 1 (**F**)
- [docs/adr/0003-plugcharge-port.md](../adr/0003-plugcharge-port.md) — EMAID prefix dependency on `TR-03` and Hubject OPCP requirement (**F**)
- [docs/adr/0005-hub-sequencing.md](../adr/0005-hub-sequencing.md) — Turkish CPO hub presence (ZES on Hubject) and hub sequencing (**F**)
- [docs/truth-report/2026-10-25-baseline.md](../truth-report/2026-10-25-baseline.md) — Baseline K5 status (**F**)
- `architecture/repo-plan-v2.md` & `architecture/consent-boundary-review.md` (repository root) — EPDK `C2` TR ID registry context (**F**)
