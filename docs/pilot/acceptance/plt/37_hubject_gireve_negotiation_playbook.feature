@UC-PLT-30 @PLT-FS-09 @PLT-F37 @PLT-28 @B-01 @mvp-1
Feature: Roaming Hub Commercial Negotiation Playbook for Hubject and GIREVE
  As the Corridor Pilot BizDev owner
  I want a structured negotiation one-sheet for Hubject and GIREVE commercial and Plug&Charge terms in EV_PNC_docs
  So that human-led hub negotiations use an Ackerman 65/85/95/100% ladder toward the confidential K6 ceiling with a precise final number, trade four mandatory non-cash terms, disarm skepticism via an accusation audit, and uncover three black swans per hub without leaking the confidential K6 cap or running autonomous agent outreach

  @happy @hub-negotiation @K6
  Scenario: Hubject and GIREVE negotiation one-sheet defines Ackerman ladder, non-cash trades, calibrated questions, and three black swans per hub
    Given the asymmetric hub strategy for Hubject OICP/OPCP and GIREVE PNCP and the public-repository K6 redaction rule in go-no-go.md
    When the hub negotiation one-sheet is finalized in EV_PNC_docs and validated by hubneg-check
    Then it defines commercial targets and the 65% / 85% / 95% / 100% Ackerman ladder toward the K6 ceiling ending on a precise non-round final number while keeping the actual K6 EUR ceiling off-repo
    And it defines all four mandatory non-cash terms to trade: pilot reference, Plug&Charge volume, KVKK clause, and contract term <= 12 months
    And it includes accusation-audit lines addressing "a Turkish start-up with almost no CPOs on your hub"
    And it includes open-ended calibrated questions and at least three distinct black swans for Hubject and three distinct black swans for GIREVE with an explicit rule that humans run all meetings

  @negative @validation
  Scenario: Incomplete hub negotiation one-sheet, round final number, contract term over 12 months, or leaked contact fails closed
    Given a hub negotiation one-sheet missing the 65/85/95/100% Ackerman ladder, using a round final number, omitting any of the four non-cash trade terms, permitting a contract term above 12 months, missing "a Turkish start-up with almost no CPOs on your hub", providing fewer than three black swans for either Hubject or GIREVE, omitting the human-led meeting rule, or containing an e-mail address
    When hubneg-check validates the document
    Then validation fails closed with explicit error diagnostics and a non-zero exit code

  @idempotency @validation
  Scenario: Re-running hubneg-check on an unchanged hub negotiation one-sheet is deterministic and side-effect free
    Given a valid Hubject and GIREVE negotiation one-sheet in EV_PNC_docs
    When hubneg-check runs twice against the same file
    Then both runs return identical OK summaries and leave the document untouched
