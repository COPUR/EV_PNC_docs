@UC-PLT-23 @PLT-FS-09 @PLT-F26 @PLT-16 @P0-10 @mvp-1
Feature: CPO Negotiation Playbook and LOI Template
  As the Corridor Pilot BizDev owner
  I want a structured CPO negotiation one-sheet and non-binding Pilot LOI template in EV_PNC_docs
  So that human-led pilot outreach addresses CPO concerns, exchanges non-cash value, and progresses K1 corridor coverage without autonomous agent outreach

  @happy @cpo-negotiation @loi
  Scenario: CPO negotiation one-sheet and LOI template prepare human-led pilot outreach
    Given the ranked corridor CPO shortlist and commercial positioning for the Istanbul-Bodrum corridor pilot
    When the negotiation pack is finalized in EV_PNC_docs and validated by cpoloi-check
    Then it includes the accusation audit addressing "you will steal our customers"
    And it includes calibrated questions and non-cash terms covering data, utilization, and marketing
    And it includes a non-binding Pilot LOI template with an explicit rule that humans run all meetings and negotiations

  @negative @validation
  Scenario: Incomplete negotiation pack or private contact leak fails validation closed
    Given a negotiation one-sheet missing the accusation audit, any non-cash term pillar, the LOI template, or the human-led meeting rule, or containing an email address
    When cpoloi-check validates the document
    Then validation fails closed with explicit error diagnostics and a non-zero exit code

  @idempotency @validation
  Scenario: Re-running cpoloi-check on an unchanged negotiation pack is deterministic and side-effect free
    Given a valid CPO negotiation one-sheet and LOI template in EV_PNC_docs
    When cpoloi-check runs twice against the same file
    Then both runs return identical OK summaries and leave the document untouched
