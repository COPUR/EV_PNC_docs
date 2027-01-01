@PLT-48 @UC-PLT-22 @PLT-FS-09 @PLT-F81
Feature: Bulgaria Corridor Roaming Coverage Assessment
  As the BizDev agent preparing the Türkiye–Europe EV corridor
  I want a verified assessment confirming GIREVE has no Bulgaria (BG) coverage and mapping BG corridor coverage via Hubject and e-clearing.net
  So that cross-border Europe routes through Bulgaria have zero roaming blind spots.

  Background:
    Given the PLT-48 Bulgaria Corridor Coverage Assessment is published
    And the WorkflowIdPattern is "/plt/corridor-cpo-coverage/corridor-pilot-readiness/mvp-1/bulgaria-corridor-coverage/v01/assess-bg-corridor"

  Scenario: Confirm GIREVE has no Bulgaria coverage
    When the BG hub coverage register is validated
    Then GIREVE is explicitly recorded with bg_covered=false and verified evidence note

  Scenario: Assess Bulgaria corridor roaming coverage via Hubject and e-clearing.net
    When the BG hub coverage register is validated
    Then Hubject and e-clearing.net are explicitly assessed with protocol, BG corridor CPOs, and Europe transit route coverage

  Scenario: Fail-closed validation rejects missing hubs or inconsistent GIREVE BG status
    Given a BG corridor CSV missing Hubject, e-clearing.net, or GIREVE
    When bgcorridor-check runs
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
