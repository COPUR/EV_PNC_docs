@UC-PLT-39 @PLT-FS-08 @PLT-F47 @PLT-38 @P1-15 @TR-18 @mvp-1
Feature: STRIDE Threat Model for Edge, OCPI, Hub mTLS, Consent Gate, Key Vault (TR-18), and Payments
  As the EV PnC Security and Platform Architecture team
  I want a machine-validated STRIDE threat model covering edge OIDC/BFF, bilateral OCPI 2.2.1, hub mTLS identities, the consent gate, the TR-18 key vault, and PSP payment flows
  So that every trust boundary has explicit STRIDE coverage, every high or critical risk maps to an actionable backlog card, and PO review status is tracked without fabrication

  @happy @stride @TR-18
  Scenario: STRIDE register covers all six trust boundaries and links every high or critical risk to a backlog card
    Given the PLT-38 STRIDE threat register CSV and companion Markdown specification in EV_PNC_docs
    When threatmodel-check validates the threat register and companion Markdown specification
    Then all six trust boundaries (driver edge, bilateral OCPI, hub mTLS identities, consent gate, TR-18 key vault, and PSP payments) and all six STRIDE categories are covered
    And every high or critical risk row references a valid backlog card key
    And PO review readiness stays fail-closed while PO sign-off is pending and turns ready only when all rows carry verified PO review references

  @negative @validation @fail-closed
  Scenario: High risk without backlog card, missing trust boundary, fabricated PO review, or leaked email fails closed
    Given a STRIDE threat register or specification that omits a mandatory trust boundary or STRIDE category, leaves a high or critical risk without a backlog card, marks po_reviewed without a reference, omits TR-18 key vault coverage, or contains a personal email
    When threatmodel-check validates the inputs
    Then validation fails closed with explicit error diagnostics and a non-zero exit code

  @idempotency @validation
  Scenario: Re-running threatmodel-check on unchanged threat model artifacts is deterministic and side-effect free
    Given valid PLT-38 STRIDE threat register CSV and Markdown specification documents in EV_PNC_docs
    When threatmodel-check executes repeatedly with identical arguments
    Then every run emits an identical validation summary and modifies zero files
