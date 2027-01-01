@PLT-47 @TR-15 @UC-PLT-30 @PLT-FS-09 @PLT-F80 @UC-PLT-BACKLOG @PLT-FS-BACKLOG @PLT-F-47
Feature: e-clearing.net Phase 5 Business Outreach and Gated Technical Survey (TR-15)
  In order to sequence e-clearing.net ECHX onboarding efficiently in Phase 5 without wasting engineering effort before commercial viability is confirmed
  As the BizDev owner of the PLT corridor pilot
  I want the Phase 5 business outreach email (Q-EC-10, 11, 12, 14, 15) drafted and sent first, and the technical survey (Q-EC-01..09, 13, 16..22) strictly gated until after the business reply

  Background:
    Given the outreach playbook at "docs/pilot/plt-47-eclearing-outreach-and-survey.md"
    And the question register at "docs/pilot/plt-47-eclearing-questions.csv"
    And the workflow verification pattern "/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/eclearing-outreach-survey/v01/track-eclearing-outreach"

  @happy @phase-5 @business-first
  Scenario: Phase 5 business outreach email covers Q-EC-10, 11, 12, 14, 15 before technical survey
    When "eclearing-check" validates the outreach playbook and question register
    Then Wave 1 business email targets Phase 5 and contains exactly "Q-EC-10", "Q-EC-11", "Q-EC-12", "Q-EC-14", and "Q-EC-15"
    And Wave 2 technical survey contains all 17 remaining questions ("Q-EC-01..09", "Q-EC-13", "Q-EC-16..22") gated on "after_business_reply"
    And ADR-0004 (OCPI 2.2.1 only, no OCHP client) and human-led external email dispatch are preserved

  @negative @fail-closed
  Scenario: Dispatching the technical survey before business reply or omitting any Q-EC question fails closed
    Given a business outreach state where no business reply has been received, or a register missing a Q-EC question or assigning a Wave 1 question to Wave 2
    When "CanDispatchTechnicalSurvey" or "ValidateFiles" runs
    Then it fails closed with an explicit error and does not unlock Wave 2

  @idempotency
  Scenario: Re-running eclearing-check on the same playbook and question register is deterministic and side-effect free
    When "eclearing-check" executes twice on the same inputs
    Then both runs return exit code 0 with identical summary output and zero file mutations
