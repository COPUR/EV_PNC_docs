# EV_PNC_docs PR #14 ADR Review Resolution & DEC Gate Reconciliation (`PLT-57`)

- **Card**: `PLT-57` (`lnmrouzdjygci1bz0qwhbafc`)
- **Target Pull Request**: `COPUR/EV_PNC_docs#14` (`docs/adr-0012-java26-adr0024-0025-pilot-gate` @ `077a30b6b77350d5c7756a119a2cd1d6543c628e`)
- **Use Case**: `UC-PLT-18` (EV PnC Documentation and ADR Single Source of Truth)
- **Feature**: `PLT-F89` (`docs/pilot/acceptance/plt/89_evpnc_docs_pr14_review.feature`)
- **Workflow ID**: `/plt/evpnc-docs-ssot/program-docs-governance/mvp-1/pr14-adr-review-fix/v01/resolve-pr14-review`
- **Authority Roles**: `product-owner` (ADR & DEC acceptance), `cicd-agent` (merge & final status gate), `PLT Platform` (`platform-agent` documentation SSOT)
- **Related Controls**: `ADR-0012`, `ADR-0021`, `ADR-0024`, `ADR-0026`, `DEC-38`, `DEC-39`

---

## 1. PR #14 Review Audit & Supersession Facts

`COPUR/EV_PNC_docs#14` (`docs(adr): align ADR-0012 Java 26/Boot 4.1.2, propose ADR-0024/0025 & 2026-12-07 checklist`) received two deterministic CI `CHANGES_REQUESTED` reviews (`exit status 128` on commits `2c41eaeba412` and `077a30b6b773`) and was closed on `2026-12-24` per `product-owner` approval because its edits conflicted with `main` and contradicted the platform's Java 25 LTS standard (`ADR-0026`).

Every review finding and file scope from PR #14 is explicitly dispositioned below and machine-checked via `docs/pilot/plt-57-pr14-review-dispositions.csv`:

| Item ID | PR #14 Scope | Reviewed Commit / Ref | Linked DEC | DEC Status | Disposition | Verified Rationale & `main` Reconciliation |
|---|---|---|---|---|---|---|
| `REV-01` | `CI-REVIEW` (`PRR_kwDOVWiN0s8AAAABblQpVw`) | `2c41eaeba412` | `NONE` | `N/A` | `closed_superseded` | Deterministic CI reviewer failed with `exit status 128` on unpinned/conflicting draft commit `2c41eaeba412`; superseded by SHA-pinned `auditor.yml` / `review.yml` workflows on `main` (`PR #95`). |
| `REV-02` | `CI-REVIEW` (`PRR_kwDOVWiN0s8AAAABblRamw`) | `077a30b6b773` | `NONE` | `N/A` | `closed_superseded` | Deterministic CI reviewer failed with `exit status 128` on self-marked `accepted` commit `077a30b6b773`; PR #14 closed on `2026-12-24` per `product-owner` approval. |
| `REV-03` | `ADR-0012` (`0012-runtime-and-frameworks.md`) | `077a30b6b773` | `NONE` | `N/A` | `preserved_java25_lts` | PR #14 attempted to rewrite `ADR-0012` Decision 1 from `Java 25 (LTS)` to `Java 26`. Rejected: `ADR-0012` Decision 1 on `main` preserves `Java 25 (LTS)` and `ADR-0026` standardizes bounded-context services on Java 25 LTS. |
| `REV-04` | `ADR-0024` (Portfolio Python boundary vs. number `0024`) | `077a30b6b773` | `DEC-38` | `Proposed` | `number_reassigned_dec_proposed` | PR #14 prematurely marked its `ADR-0024` draft `accepted` before landing on `main`. On `main`, number `0024` is allocated to `0024-ev-navigator-polyglot-durable-agent-orchestration.md` (`proposed`, `PR #23`). `DEC-38` remains `Proposed` until an unconflicted ADR number (`>= ADR-0027`) is merged as `accepted` on `main` by `product-owner`. |
| `REV-05` | `ADR-0025` (Supply-chain CVE SLA vs. reserved `0025`) | `077a30b6b773` | `DEC-39` | `Proposed` | `reserved_dec_proposed` | PR #14 prematurely marked its `ADR-0025` draft `accepted` off-`main`. In `docs/adr/index.md`, `ADR-0025` is reserved by open `PR #27` (`PLT-30` TRIZ contradiction register). `DEC-39` remains `Proposed` until its supply-chain/CVE SLA ADR lands on `main` with `accepted` status under a free ADR number (`>= ADR-0027`). |
| `REV-06` | `PILOT-GATE` (`2026-12-07-corridor-pilot-gate-checklist.md`) | `077a30b6b773` | `NONE` | `N/A` | `superseded_by_truth_reports` | PR #14's draft checklist referenced Java 26 and unmerged refs; superseded on `main` by `docs/truth-report/2026-12-03.md`, `docs/truth-report/2026-12-04.md`, and the dedicated pilot gate deliverables (`PLT-16`, `PLT-17`, `PLT-27`, `PLT-47`, `PLT-50`). |

---

## 2. Hard ADR & DEC Governance Invariants (`UC-PLT-18`)

1. **No Off-`main` ADR Acceptance**: An ADR is **never** considered accepted while it exists only on an unmerged branch or closed PR. `DEC-38` and `DEC-39` MUST remain `Proposed` unless and until their corresponding ADR files exist on `main` with `Status: accepted`.
2. **Java 25 LTS Consistency (`ADR-0012` & `ADR-0026`)**: `docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md` Decision 1 MUST retain `Java 25 (LTS` in alignment with `ADR-0026` (`Use one repository per EV PnC bounded context`).
3. **Separation of Duties**: Squad agents open branches, run `pr14adr-check`, and report head SHA and CI evidence; merging to `main` is restricted to `cicd-agent` and `product-owner`, and transitioning `DEC` cards to `Accepted` belongs solely to `product-owner`.

---

## 3. Verification Command

```bash
cd tools && go run ./cmd/pr14adr-check ../docs/pilot/plt-57-pr14-adr-review-resolution.md ../docs/pilot/plt-57-pr14-review-dispositions.csv ../docs/adr/index.md ../docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md
```
