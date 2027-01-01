@PLT-50 @TR-28 @UC-PLT-30 @PLT-FS-09 @PLT-F83 @UC-PLT-BACKLOG @PLT-FS-BACKLOG @PLT-F-50
Feature: GIREVE Support Hours, SLA Gap Analysis, Cover Plan, and ECHX Roles (TR-28)
  In order to protect our 24/7 Turkish driver support SLA when operating over GIREVE IOP/PNCP and plan Phase 5 ECHX operational roles
  As the Product Owner of the PLT corridor pilot
  I want GIREVE GTC Annexes 1 and 4 audited against our 24/7 Turkish support line with every gap paired with a concrete cover plan and ECHX operational roles documented

  Background:
    Given the SLA gap and cover plan document at "docs/pilot/plt-50-gireve-sla-cover-plan-and-echx-roles.md"
    And the structured gap register at "docs/pilot/plt-50-gireve-sla-gaps.csv"
    And the workflow verification pattern "/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/gireve-sla-gap-plan/v01/publish-sla-cover-plan"

  @happy @gireve-sla @echx-roles
  Scenario: GIREVE GTC Annexes 1 and 4 are audited against 24/7 Turkish support with a cover plan for every gap and ECHX roles defined
    When "girevesla-check" validates the SLA cover plan and gap register
    Then both GTC Annex 1 (support hours) and GTC Annex 4 (SLA and availability) are explicitly audited with honest epistemic status (F/U)
    And every identified gap against the 24/7 Turkish support line (Europe/Istanbul UTC+3) has a concrete operational cover plan and owner role
    And ECHX (e-clearing.net) operational roles for Phase 5 (OCPI 2.2.1 per ADR-0004) are clearly assigned

  @negative @fail-closed
  Scenario: Missing Annex 1 or Annex 4 coverage, uncovered SLA gap, or missing ECHX roles fails closed
    Given a gap register row with an empty cover plan, invalid epistemic status, or missing Annex 1/Annex 4 coverage
    When "girevesla-check" runs
    Then validation fails closed with explicit ERROR diagnostics and non-zero exit code

  @idempotency
  Scenario: Re-running girevesla-check on identical TR-28 artifacts is deterministic and side-effect free
    When "girevesla-check" runs twice on the canonical document and gap register
    Then both runs exit 0 with identical summary output and zero file changes
