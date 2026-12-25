@PLT-29 @UC-PLT-20 @PLT-FS-08 @PLT-F38
Feature: EPDK and e-Devlet Stakeholder Engagement One-Sheet
  As the BizDev agent preparing the national enabler technical workshop
  I want a concise, validated stakeholder engagement one-sheet for EPDK and e-Devlet
  So that the workshop opens with a transparent accusation audit, addresses institutional fears, presents the open-source zero-state-cost offer, and asks calibrated technical questions.

  Scenario: Accusation audit addresses private company asking state to host infrastructure
    When the PLT-29 stakeholder one-sheet is validated
    Then it includes an explicit Accusation Audit addressing "a private company asks the state to host infrastructure"

  Scenario: Institutional needs and fears cover data quality, liability, and build cost
    When the PLT-29 stakeholder one-sheet is validated
    Then it explicitly addresses EPDK and e-Devlet needs and fears around data quality, liability, and build cost

  Scenario: Offer presents open-source reference implementation with zero state build cost
    When the PLT-29 stakeholder one-sheet is validated
    Then it clearly states the open-source reference implementation offer with no state build cost

  Scenario: Calibrated questions prepare the technical workshop
    When the PLT-29 stakeholder one-sheet is validated
    Then it includes calibrated How/What technical workshop questions for EPDK and e-Devlet
    And validation fails closed if any required section is missing
