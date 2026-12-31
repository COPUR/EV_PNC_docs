# PLT-49: Hubject Plug&Charge Direct Quarterly Tracking Note

- **Card:** `PLT-49` (Epic E2: Roaming hubs: Hubject and GIREVE | Owner: BizDev agent | Points: 1)
- **Traceability:** `UC-PLT-21` / `PLT-FS-08` / `PLT-F82`
- **Gherkin:** `docs/pilot/acceptance/plt/82_hubject_pnc_direct_tracking.feature`
- **WorkflowIdPattern:** `/plt/pnc-pki-readiness/program-docs-governance/mvp-1/hubject-pnc-direct-note/v01/publish-quarterly-note`
- **Review Quarter:** `2026-Q4`
- **Next Review Date:** `2027-03-31`

## 1. Hubject Plug&Charge Direct Scope

Hubject Plug&Charge Direct enables CPOs and OEMs/eMSPs to adopt ISO 15118-2/-20 certificate provisioning and contract-certificate authorization directly through Hubject's V2G PKI without requiring full bilateral roaming integration for every partner.

## 2. Overlap with Our Guest + Plug&Charge Promise

| Capability | Hubject Plug&Charge Direct | Our Guest + Plug&Charge Promise | Overlap & Differentiation |
| --- | --- | --- | --- |
| **ISO 15118 Plug&Charge** | Direct V2G PKI + Hubject roaming ecosystem | Multi-hub & bilateral OCPI 2.2.1 + Plug&Charge port (ADR-0003) | **Partial overlap**: Hubject accelerates PKI onboarding, while our port avoids single-PKI lock-in |
| **Ad-hoc Guest Charging** | Not a domestic guest-payment or EPDK tariff-disclosure layer | Transparent all-in guest pricing (ADR-0006) + instant QR/card pre-auth | **Zero overlap**: our guest flow covers non-PnC vehicles and non-hub domestic CPOs |
| **Domestic Non-Hub CPOs** | Limited to Hubject-connected CPOs | Covers non-hub domestic CPOs via bilateral OCPI 2.2.1 | **Differentiator**: national corridor continuity across both hub and non-hub CPOs |

## 3. Quarterly Action & Monitoring Triggers

- **Current stance:** Use Hubject V2G PKI as the primary Plug&Charge onboarding path (ADR-0002/ADR-0003) while keeping the Plug&Charge port abstracted and preserving our transparent guest-charging + bilateral OCPI differentiation.
- **Re-evaluation triggers for next quarter (`2027-03-31`):** Any Hubject Plug&Charge Direct pricing change, domestic CPO direct-adoption announcements, or ISO 15118-20 multi-contract rollout milestones.

## 4. Automated Validation

Run from `tools/`:

```bash
go run ./cmd/pncdirect-check ../docs/compliance/plt-49-hubject-pnc-direct-quarterly-note.md
```
