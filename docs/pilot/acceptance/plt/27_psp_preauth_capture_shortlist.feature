@UC-PLT-24 @PLT-FS-08 @PLT-F27 @PLT-17 @P0-11 @mvp-1
Feature: PSP Pre-Authorization and Capture Shortlist
  As the EV PnC Payments and Commercial Architecture team
  I want Masterpass, iyzico, PayTR, and a fourth candidate PSP evaluated on pre-auth/capture, Law 6493 split payouts, foreign cards with 3DS, tokenization, and per-transaction fees
  So that EV_PNC_payments wires a primary and fallback PSP supporting non-custodial CDR settlement without holding funds

  @happy @psp-shortlist
  Scenario: Candidate PSPs are compared on pre-auth/capture, split payouts, 3DS, tokenization, and fees
    Given Masterpass, iyzico, PayTR, and a fourth candidate PSP are evaluated against P0-05 non-custodial money-flow rules
    When the PSP shortlist and comparison CSV are published in EV_PNC_docs and checked by pspshortlist-check
    Then every candidate documents pre-auth/capture, split payouts, foreign cards with 3DS, tokenization, and per-transaction fee bands
    And exactly one Law 6493 licensed primary PSP and one Law 6493 licensed fallback PSP are selected

  @negative @validation
  Scenario: Missing required PSP candidate, uncapable primary/fallback selection, invalid fee format, or leaked e-mail fails closed
    Given a PSP comparison CSV or specification missing Masterpass/iyzico/PayTR, missing a fourth PSP, selecting an unlicensed primary PSP, or leaking a private e-mail address
    When pspshortlist-check validates the inputs
    Then validation fails closed with explicit diagnostics and a non-zero exit code

  @idempotency @validation
  Scenario: Re-running pspshortlist-check on unchanged PSP shortlist artifacts is deterministic
    Given valid PSP comparison CSV and shortlist Markdown documents in EV_PNC_docs
    When pspshortlist-check runs twice with the same arguments
    Then both runs report identical OK summaries and modify zero files
