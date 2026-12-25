@PLT-31 @UC-PLT-32 @PLT-FS-09 @PLT-F40
Feature: Pilot Cohort Recruitment and Statistical Sample-Size Plan
  As the Data agent preparing the corridor pilot
  I want a statistically grounded minimum-trips sample-size plan, concrete recruitment channels, explicit KVKK consent route, and peak-window sampling coverage
  So that every pilot KPI reaches its stated margin of error with zero acquisition blind spots.

  Background:
    Given the PLT-31 Pilot Cohort Recruitment Plan is published
    And the WorkflowIdPattern is "/plt/pilot-cohort-recruitment/corridor-pilot-readiness/mvp-1/cohort-sample-size-plan/v01/publish-recruitment-plan"

  Scenario: Minimum trips per KPI and per family are defined for a stated margin of error
    When the cohort sample-size CSV is validated
    Then every KPI row defines family, confidence_level, margin_of_error_pct, min_trips, and peak_window_share_pct
    And min_trips is positive and margin_of_error_pct is strictly within (0, 10]

  Scenario: All five required recruitment channels and consent route are specified
    When the PLT-31 recruitment plan specification is validated
    Then it covers EV owner communities, rental fleets, Togg owner groups, ZES users, and Trugo users
    And it defines the explicit KVKK opt-in consent route before telemetry collection

  Scenario: Peak-window sampling and corridor coverage are explicitly planned
    When the PLT-31 recruitment plan is validated
    Then peak-window sampling windows (weekend/holiday highway peaks) and minimum peak share are specified

  Scenario: Fail-closed validation rejects missing channels or invalid sample sizes
    Given a cohort sample-size CSV with zero min_trips or missing margin of error
    When cohortplan-check runs
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
