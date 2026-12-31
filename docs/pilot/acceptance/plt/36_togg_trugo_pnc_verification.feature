@UC-PLT-21 @PLT-FS-08 @PLT-F36 @PLT-27 @TR-11 @mvp-1
Feature: Togg and Trugo ISO 15118 Plug&Charge Verification
  As the EV PnC Platform and Plug&Charge Architecture team
  I want written answers or field/simulator test evidence verifying Togg/Trugo AutoCharge vs ISO 15118-2 Plug&Charge, Togg WMI (NL1) and PCID presence in the Hubject Provisioning Certificate Pool (PCP), and Trugo EVSE trust of Hubject V2G Root CAs
  So that the result feeds Gate K3 directly and no ISO 15118 Plug&Charge promise is made in the Istanbul-Bodrum corridor pilot without verified K3 clearance

  @happy @pnc-verification @K3
  Scenario: Written answers or test results confirm Togg/Trugo ISO 15118 and Hubject V2G PKI trust before any pilot promise
    Given the TR-11 verification register and specification in EV_PNC_docs covering AutoCharge vs ISO 15118-2, Togg WMI/PCID in Hubject PCP, and Trugo EVSE Hubject V2G Root trust
    When toggtrugo-check validates the TR-11 evidence CSV and companion Markdown specification
    Then every canonical TR-11 question records an explicit technical determination, evidence label, K3 gate contribution, and pilot Plug&Charge promise guardrail
    And while third-party OEM, CPO, or Hubject PCP confirmations remain pending, Gate K3 Togg/Trugo Plug&Charge readiness stays fail-closed (no pilot Plug&Charge promise permitted)
    And Gate K3 Togg/Trugo Plug&Charge readiness turns ready only when ISO 15118-2 contract support, Togg WMI NL1 PCP enrollment, and Trugo EVSE Hubject V2G Root trust are all confirmed with F-labelled written or test evidence

  @negative @validation
  Scenario: Unverified pilot Plug&Charge promise, fabricated F-label evidence, invalid WMI, or leaked contact fails closed
    Given a TR-11 evidence CSV or specification that permits a pilot Plug&Charge promise without confirmed F-labelled K3 evidence, omits a mandatory TR-11 question, uses an invalid 3-character WMI, or leaks a personal e-mail address
    When toggtrugo-check validates the inputs
    Then validation fails closed with explicit error diagnostics and a non-zero exit code

  @idempotency @validation
  Scenario: Re-running toggtrugo-check on unchanged TR-11 verification artifacts is deterministic and side-effect free
    Given valid TR-11 evidence CSV and specification Markdown documents in EV_PNC_docs
    When toggtrugo-check runs twice with the same arguments
    Then both runs emit identical validation summaries and modify zero files
