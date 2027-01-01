@PLT-57 @PR-14 @UC-PLT-18 @PLT-FS-08 @PLT-F89 @UC-PLT-BACKLOG @PLT-FS-BACKLOG @PLT-F-57
Feature: EV_PNC_docs PR #14 ADR Review Resolution and DEC Gate Reconciliation (PLT-57)
  In order to maintain EV_PNC_docs as the single source of truth for ADRs without premature DEC acceptance or runtime stack drift
  As the Product Owner of the PLT Platform squad
  I want every CHANGES_REQUESTED finding on EV_PNC_docs PR #14 (ADR-0012, ADR-0024, ADR-0025) audited and reconciled against main and DEC-38/DEC-39

  Background:
    Given the PR #14 ADR review resolution dossier at "docs/pilot/plt-57-pr14-adr-review-resolution.md"
    And the structured PR #14 review disposition register at "docs/pilot/plt-57-pr14-review-dispositions.csv"
    And the ADR index at "docs/adr/index.md" and runtime ADR at "docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md"
    And the workflow verification pattern "/plt/evpnc-docs-ssot/program-docs-governance/mvp-1/pr14-adr-review-fix/v01/resolve-pr14-review"

  @happy @pr14-resolution @dec-governance
  Scenario: Every PR #14 review item (CI exit-128 checks, ADR-0012 Java 25 LTS alignment, ADR-0024/DEC-38, ADR-0025/DEC-39, and pilot checklist) has an explicit verified disposition
    When "pr14adr-check" validates the PR #14 resolution dossier, disposition register, and live main ADR files
    Then both deterministic CI CHANGES_REQUESTED review items (commits "2c41eaeba412" and "077a30b6b773") and all three ADR scopes ("ADR-0012", "ADR-0024", "ADR-0025") are explicitly dispositioned
    And "ADR-0012" on main preserves "Java 25 (LTS" for bounded-context backend services consistent with "ADR-0026"
    And "DEC-38" and "DEC-39" remain "Proposed" while their PR #14 ADR proposals are not accepted on main
    And merge and DEC "Accepted" transitions are restricted to "cicd-agent" and "product-owner" with zero personal identity leaks

  @negative @fail-closed
  Scenario: Missing review disposition, premature DEC Accepted status before main merge, Java 26 regression in ADR-0012 Decision 1, or PII leak fails closed
    Given a disposition register or ADR input that omits an ADR scope, marks DEC-38 or DEC-39 as "Accepted" while absent or proposed on main, regresses ADR-0012 Decision 1 away from Java 25 LTS, or leaks personal email addresses
    When "pr14adr-check" runs
    Then validation fails closed with explicit ERROR diagnostics and non-zero exit code

  @idempotency
  Scenario: Re-running pr14adr-check on identical PLT-57 artifacts is deterministic and side-effect free
    When "pr14adr-check" runs twice on the canonical dossier, CSV register, ADR index, and ADR-0012
    Then both runs exit 0 with identical summary output and zero file changes
