@PLT-49 @UC-PLT-21 @PLT-FS-08 @PLT-F82
Feature: Hubject Plug&Charge Direct Quarterly Tracking Note
  As the BizDev agent monitoring PKI and Plug&Charge readiness
  I want a quarterly tracking note assessing Hubject Plug&Charge Direct overlap with our guest + Plug&Charge promise
  So that product positioning, PKI sourcing, and commercial differentiation stay current every quarter.

  Background:
    Given the PLT-49 quarterly note is published
    And the WorkflowIdPattern is "/plt/pnc-pki-readiness/program-docs-governance/mvp-1/hubject-pnc-direct-note/v01/publish-quarterly-note"

  Scenario: Quarterly note records Hubject Plug&Charge Direct overlap and differentiation
    When the PLT-49 quarterly note is validated
    Then it includes the review quarter, Hubject Plug&Charge Direct scope, overlap with our guest + Plug&Charge promise, and next quarterly review date

  Scenario: Fail-closed validation rejects missing quarter, overlap analysis, or next review date
    Given an incomplete quarterly note missing overlap analysis or next review date
    When pncdirect-check runs
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
