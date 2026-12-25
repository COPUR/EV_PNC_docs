@PLT-30 @UC-PLT-31 @PLT-FS-08 @PLT-F39
Feature: TRIZ Architectural Contradiction Register ADR
  As the platform architect
  I want all 6 named TRIZ architectural contradictions published in a formal ADR with prime benefit, ultimate goal, chosen resolution, and named separation principle
  So that trade-offs are resolved systematically without accidental regression.

  Scenario: All 6 named contradictions are documented in ADR-0025
    When the TRIZ Architectural Contradiction Register ADR is validated
    Then it documents all 6 contradictions:
      | contradiction                                    |
      | Transparent guest price vs margin                |
      | Data freshness vs API load                       |
      | Revocation within 15 min vs decision p95 50 ms   |
      | Zero-interaction Plug&Charge vs clear consent    |
      | Corridor breadth vs pilot capacity               |
      | Hub dependence vs independence                   |

  Scenario: Every contradiction specifies prime benefit, ultimate goal, chosen resolution, and valid separation principle
    When the TRIZ contradiction CSV register is validated
    Then every row has non-empty prime_benefit, ultimate_goal, chosen_resolution
    And separation_principle is one of time, space, condition, or system

  Scenario: ADR-0025 is registered in mkdocs navigation and ADR index
    When documentation navigation is checked
    Then ADR-0025 appears in mkdocs.yml and docs/adr/0025-triz-architectural-contradiction-register.md exists

  Scenario: Fail-closed validation rejects missing contradictions or invalid separation principles
    Given a TRIZ register CSV missing a required contradiction or using an unknown separation principle
    When trizadr-check runs
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
