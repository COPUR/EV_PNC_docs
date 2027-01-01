# e-clearing.net Phase 5 Business Outreach & Gated Technical Survey (`TR-15` / `PLT-47`)

- **Card**: `PLT-47` (`TR-15`)
- **Use Case**: `UC-PLT-30` (Roaming Hub Commercial Negotiation Playbook)
- **Feature**: `PLT-F80` (`docs/pilot/acceptance/plt/80_eclearing_outreach_survey.feature`)
- **Workflow ID**: `/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/eclearing-outreach-survey/v01/track-eclearing-outreach`
- **Owner**: BizDev agent (human-led dispatch; no automated external email send)
- **Architecture Guardrail**: `ADR-0004` (`docs/adr/0004-echx-ocpi-only.md`) — connect to ECHX over **OCPI 2.2.1 only**; never build an OCHP/OCHPdirect client.

---

## 1. Sequencing & Phase 5 Gate Rule

e-clearing.net sits in **Phase 5** of the rollout (European cross-border roaming after Turkish corridor pilot CPOs on Hubject and GIREVE). To avoid premature engineering effort before commercial viability is confirmed:

1. **Wave 1 — Business Email First (Phase 5)**: The BizDev owner sends a concise commercial inquiry covering only the five commercial/onboarding questions (`Q-EC-10`, `Q-EC-11`, `Q-EC-12`, `Q-EC-14`, `Q-EC-15`).
2. **Gate Condition (`after_business_reply`)**: Wave 2 technical questions (`Q-EC-01..09`, `Q-EC-13`, `Q-EC-16..22`) remain **locked** until a written business reply is received and logged by the BizDev owner.
3. **Human-Led Dispatch**: Automated agents prepare and validate the email and survey register only; the human owner reviews and sends external communications.

---

## 2. Wave 1 — Phase 5 Business Email Draft (`Q-EC-10, 11, 12, 14, 15`)

- **Phase**: `phase_5`
- **Channel**: Human-led business email from BizDev owner
- **Subject**: `EV eMSP Roaming Partnership Inquiry — ECHX OCPI 2.2.1 Commercial Terms (Phase 5)`

> Hello e-clearing.net Business Development Team,
>
> We are preparing Phase 5 European roaming expansion for our EV e-Mobility Service Provider (eMSP) platform and intend to connect to ECHX via **OCPI 2.2.1** (`ADR-0004`). Before initiating a technical onboarding survey, could you confirm five commercial points?
>
> 1. **Q-EC-10 (Membership & Onboarding Fees)**: What are the current onboarding, annual membership, and per-CDR/transaction fees for an eMSP connecting via ECHX?
> 2. **Q-EC-11 (Turkish / Non-EU Entity Eligibility)**: Can a Türkiye-incorporated eMSP onboard directly onto ECHX, or is an EU legal subsidiary required?
> 3. **Q-EC-12 (Bilateral vs. Multilateral Clearing)**: Does ECHX provide financial clearing/settlement or bilateral invoicing only between eMSP and connected CPOs?
> 4. **Q-EC-14 (Contract Duration & Minimum Volume)**: What are the minimum contract term, notice period, and monthly volume commitments (if any) for an early-stage eMSP?
> 5. **Q-EC-15 (Test Environment & Onboarding Lead Time)**: What is the typical timeline from contract signature to ECHX test-environment credentials and production go-live?
>
> Once we receive your commercial overview, we will follow up with our structured technical survey (`Q-EC-01..09`, `Q-EC-13`, `Q-EC-16..22`).
>
> Best regards,
> BizDev Owner — EV PnC Platform

---

## 3. Wave 2 — Gated Technical Survey (`Q-EC-01..09, 13, 16..22`)

Dispatched **only after** Wave 1 business reply (`after_business_reply`). All 17 technical questions are tracked in `docs/pilot/plt-47-eclearing-questions.csv`:

- **Protocol & OCPI 2.2.1 Compatibility (`Q-EC-01`–`Q-EC-06`)**: Supported OCPI 2.2.1 modules/roles, OCHP-to-OCPI translation fidelity, guest/app `whitelist=NEVER` live authorization (`Q-EC-04`, referenced by `ADR-0004`), tariff/location pagination limits, and async `CommandResult` timeout SLAs.
- **Security, Transport & Certificates (`Q-EC-07`–`Q-EC-09`, `Q-EC-13`)**: mTLS/TLS 1.3 requirements, static egress IP allow-listing, Base64 OCPI token rotation, and webhook/callback signature verification.
- **Settlement, CDRs, Monitoring & Plug&Charge (`Q-EC-16`–`Q-EC-22`)**: CDR delivery guarantees, late-CDR windows, dispute/reconciliation workflows, sandbox/conformance test harness, status-page/incident SLAs, and ISO 15118 Plug&Charge roadmap on ECHX.

---

## 4. Verification Command

```bash
cd tools && go run ./cmd/eclearing-check ../docs/pilot/plt-47-eclearing-outreach-and-survey.md ../docs/pilot/plt-47-eclearing-questions.csv
```
