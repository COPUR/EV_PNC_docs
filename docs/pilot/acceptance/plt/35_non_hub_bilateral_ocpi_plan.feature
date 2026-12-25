@PLT-26 @UC-PLT-29 @PLT-FS-09 @PLT-F35
Feature: Non-Hub Bilateral OCPI Plan for Turkish Roaming Corridor
  As a roaming product lead and BizDev operator
  I want a verified map of Turkish roaming platforms, hub-connected vs non-hub CPOs under EPDK rules, and a bilateral OCPI coverage plan per non-hub CPO
  So that the corridor pilot reaches national roaming coverage without blind spots.

  Background:
    Given the PLT-26 Non-Hub Bilateral OCPI Plan specification is published
    And the WorkflowIdPattern is "/plt/non-hub-bilateral-ocpi/corridor-pilot-readiness/mvp-1/bilateral-ocpi-plan/v01/publish-bilateral-plan"

  Scenario: Map all three Turkish roaming platforms
    When the bilateral OCPI plan is validated
    Then Turkish roaming platforms include Ortak Dolaşım Platformu, Ortak Şarj Platformu, and EVCify
    And each platform records its protocol, scope, and EPDK alignment

  Scenario: Classify Turkish CPOs by Hubject, GIREVE, and EPDK roaming status
    When the Turkish CPO roaming register is validated
    Then Trugo and Esarj are explicitly classified with Hubject and GIREVE connection status
    And EPDK roaming compliance rules are documented for bilateral and hub interconnections

  Scenario: Every non-hub CPO has a bilateral OCPI coverage plan
    Given a Turkish CPO not connected to Hubject or GIREVE
    When the bilateral OCPI coverage plan is validated
    Then the CPO has an explicit OCPI version target, onboarding wave, required modules, and fallback/escalation owner

  Scenario: Fail-closed validation rejects incomplete or unmapped non-hub CPOs
    Given a bilateral OCPI CSV with a non-hub CPO missing its bilateral plan or missing Trugo/Esarj
    When bilateralocpi-check runs in strict mode
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
