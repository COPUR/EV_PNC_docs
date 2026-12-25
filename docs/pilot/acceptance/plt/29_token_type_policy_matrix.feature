@PLT-19 @UC-PLT-26 @PLT-FS-08 @PLT-F29
Feature: Charging Token Type and Policy Enforcement Matrix
  As a platform architect and eMSP operator
  I want an unambiguous, machine-validated policy enforcement matrix for every OCPI 2.2.1 charging token type
  So that RFID, APP_USER, AD_HOC_USER, and EMAID sessions enforce authorization, offline fallback, and driver-facing block messages consistently.

  Background:
    Given the Charging Token Type and Policy Enforcement Matrix specification is published for PLT-19
    And the WorkflowIdPattern is "/plt/token-policy-matrix/program-docs-governance/mvp-1/token-auth-policy-spec/v01/publish-token-matrix"

  Scenario Outline: Complete policy matrix row for each supported token type
    When the matrix is validated for token type "<token_type>"
    Then the whitelist value is "<whitelist>"
    And the authorizing authority is "<authorizer>"
    And policy enforcement is checked at "<policy_check_point>"
    And offline behaviour is explicitly defined as "<offline_behaviour>"
    And the driver-facing block message code is "<message_code>" with a non-empty actionable message

    Examples:
      | token_type  | whitelist      | authorizer                                        | policy_check_point                              | offline_behaviour                                                                 | message_code          |
      | RFID        | ALLOWED_OFFLINE| eMSP online / CPO local cache when offline        | eMSP authorize API (online) + CPO local list cap  | Allow start via CPO local whitelist cache with kWh/time cap; reconcile on reconnect| POLICY_BLOCK_RFID     |
      | APP_USER    | NEVER          | eMSP online (StartSession command)                | eMSP pre-start policy engine before StartSession  | Reject start; app requires live eMSP connectivity and active policy check          | POLICY_BLOCK_APP_USER |
      | AD_HOC_USER | NEVER          | Payment gateway + CPO/eMSP real-time pre-auth     | Pre-auth payment & tariff policy check at edge    | Reject start; payment pre-authorization cannot be verified offline                 | POLICY_BLOCK_AD_HOC   |
      | EMAID       | ALLOWED        | Hubject / eMSP online (ISO 15118 contract cert)   | eMSP authorize API + contract certificate OCSP    | Allow only if CPO holds valid cached contract cert + offline policy; else reject   | POLICY_BLOCK_EMAID    |

  Scenario: Driver-facing message when a policy blocks a charging start
    Given a driver attempts to start a charging session with a blocked token
    When a policy rule rejects the start for any of RFID, APP_USER, AD_HOC_USER, or EMAID
    Then the response includes a stable machine-readable reason code
    And a clear driver-facing message in plain language explaining why the start was blocked and the next action
    And the message contains no internal stack traces, secrets, or raw personal data

  Scenario: Fail-closed validation rejects incomplete or unknown token matrix rows
    Given a token policy matrix CSV with a missing token type, invalid whitelist value, or empty offline behaviour
    When the tokenpolicy-check validator runs in strict mode
    Then validation fails with a non-zero exit code and explicit ERROR diagnostics
