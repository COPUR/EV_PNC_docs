# PLT-17 (P0-11): PSP Shortlist for Pre-Authorization and Capture

> **Public repository note.** Per [docs/index.md](../index.md), negotiated merchant quotes, private B2B commercial terms, and contact details are kept off-repo in the Product Owner's private files. Per-transaction fee bands in this document and [plt-17-psp-comparison.csv](plt-17-psp-comparison.csv) reflect published/indicative Turkish market ranges (`I`) expressed in integer basis points (`bps`) and `TRY` kuruş (`1 TRY = 100 kuruş`) until written B2B offers are signed by a human representative.

- **Card:** `PLT-17` (`[P0-11] PSP shortlist for pre-auth and capture`) · **Epic:** E4 Plug&Charge, payments and policy · **Iteration:** I2 · **Points:** 3 · **Owner:** BizDev agent
- **Dependencies:** `P0-05` (`PLT-12`: payments-domain money-flow ADR — *money flow without holding funds* under Turkish Law No. 6493; see [p0-04-counsel-package-register.md](p0-04-counsel-package-register.md) §2–3)
- **Traceability:** `UC-PLT-24` / `PLT-FS-08` / `PLT-F27`
- **Gherkin:** `docs/pilot/acceptance/plt/27_psp_preauth_capture_shortlist.feature`
- **WorkflowIdPattern:** `/plt/psp-preauth-shortlist/program-docs-governance/mvp-1/psp-comparison-selection/v01/evaluate-psp-options`
- **Machine-Checked Dataset:** [plt-17-psp-comparison.csv](plt-17-psp-comparison.csv) (`tools/cmd/pspshortlist-check`)

---

## 1. Architectural Requirements (`P0-05`, `ADR-0006`, `NAV-2`)

EV charging sessions have an **unknown final energy volume (`Wh`) at plug-in** and span multiple Charge Point Operators (CPOs) and roaming channels (`Hubject OICP`, `Bilateral OCPI 2.2.1`, and `AD_HOC_USER` guest sessions). Any selected Payment Service Provider (PSP) behind `EV_PNC_payments` (`PspPort`) must satisfy five non-negotiable constraints:

1. **Non-custodial money flow (`P0-05` / Law No. 6493):** Because the platform is not a CBRT/TCMB-licensed payment or e-money institution, customer funds must clear directly through a **Law No. 6493 licensed PSP marketplace / sub-merchant split-payout ledger** (`CPO payout + platform margin/commission`) without landing in an unlicensed custodial platform account (subject to formal counsel confirmation under `LAW-6493` in [p0-04-counsel-package-register.md](p0-04-counsel-package-register.md)).
2. **Two-step Pre-Authorization & Partial Capture (`POST /v1/guest/preauthorizations` → `ev.roaming.cdr-received.v1`):** Place a bounded `TRY` (or locked `EUR` equivalent) hold before sending OCPI `StartSession`, capture the exact `totalCapturedMinor` once the signed CDR arrives, and immediately release any unused `preauthReleasedMinor` ([guest-flow-a2-a4.md](../pilot/guest-flow-a2-a4.md) §4).
3. **Foreign Cards with 3DS 2.x (`TR-07`):** Accept international Visa/Mastercard cards with localized 3DS 2.x challenge redirects (`tr`, `en`, `de`, `nl`) and mobile wallet readiness for tourist traffic on southern corridor segments `A2` (Söke–Didim–Milas) and `A4` (Milas–Bodrum).
4. **PCI-DSS v4 Tokenization (`pspPaymentMethodToken`):** Vault raw card PANs at the PSP so `EV_PNC_payments` stores only opaque payment method tokens (`ADR-0013`), supporting both one-tap repeat app sessions and merchant-initiated (`MIT`) background Plug&Charge (`ISO 15118-2` `EMAID`) captures.
5. **Dual-PSP Resilience:** Abstract PSP calls behind a hexagonal `PspPort` adapter with idempotent PostgreSQL outbox state (`ADR-0011`, `ADR-0022`) so traffic fails over cleanly from Primary to Fallback PSP without double-holding drivers.

---

## 2. Candidate PSP Comparison Matrix

Four candidates are evaluated in [plt-17-psp-comparison.csv](plt-17-psp-comparison.csv): **iyzico**, **PayTR**, **ParamPOS** (fourth candidate: CBRT Law No. 6493 licensed payment & e-money institution), and **Masterpass Türkiye**.

| Candidate | Law 6493 Licence | Pre-Auth & Partial Capture | Marketplace Split Payouts (`P0-05`) | Foreign Cards + 3DS 2.x | Tokenization (`MIT` / PnC & Repeat) | Indicative Domestic Fee (`bps` + Fixed) | Indicative Foreign Card Fee (`bps`) | Settlement Window | Assigned Role | Label |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **iyzico** | **Yes** (CBRT licensed) | **Supported** (`preAuth` + partial `postAuth` + remainder release) | **Supported** (Marketplace Sub-Merchant API with per-item split approval) | **Supported** (Visa/MC/Troy, 3DS2 challenge, multi-currency) | **Supported** (PCI-DSS L1 `cardUserKey` / `cardToken` + MIT recurring) | `219–299 bps` + `25 kuruş` | `290–390 bps` | `T+1` to `T+7` | **Primary PSP** | **I** |
| **PayTR** | **Yes** (CBRT licensed) | **Supported** (Direct API pre-auth hold + partial capture / void) | **Supported** (Marketplace Platform sub-merchant split payout API) | **Supported** (International Visa/MC with 3DS2) | **Supported** (Direct API `utoken` / `ctoken` card storage) | `199–289 bps` + `0 kuruş` | `280–380 bps` | `T+1` to `T+7` | **Fallback PSP** | **I** |
| **ParamPOS** | **Yes** (CBRT licensed) | **Supported** (Pre-auth + capture API) | **Supported** (Marketplace sub-merchant split settlement) | **Supported** (3DS2 domestic & foreign cards) | **Supported** (Card storage / token vault API) | `210–310 bps` + `25 kuruş` | `295–395 bps` | `T+1` to `T+7` | **Commercial Benchmark (#3)** | **I** |
| **Masterpass Türkiye** | *Via paired acquirer / PSP* | *Via paired acquirer / PSP* | **Unsupported standalone** (not a settlement institution) | **Supported** (3DS2 routed to paired acquirer) | **Supported** (Mastercard network consumer card-on-file vault) | *Acquirer passthrough* (`0` fixed) | *Acquirer passthrough* | *Via paired acquirer* | **Optional Phase 2 Wallet Vault** | **F** |

---

## 3. Per-Transaction Fee Impact on Session Economics (`ADR-0006` & `K8`)

Using the illustrative `30 kWh` corridor DC session from [guest-flow-a2-a4.md](../pilot/guest-flow-a2-a4.md) §2 (`739 kuruş/kWh` VAT-inclusive → gross capture `22,170 kuruş` = `221.70 TRY`):

- **Domestic card session (`~250 bps` midpoint + `25 kuruş`):** `~554 + 25 = 579 kuruş` (`5.79 TRY`, `~2.61%` effective take rate), leaving comfortable headroom inside the `<= 20%` (`2000 bps`) defensive margin ceiling (`CP-PRICE-002`) and `+15%` direct-card band (`K8`).
- **Foreign tourist card session on A2/A4 (`~340 bps` midpoint + `25 kuruş`):** `~754 + 25 = 779 kuruş` (`7.79 TRY`, `~3.51%` effective take rate), absorbed within the locked `ADR-0006` margin or CPO commission under `TR-01` Fallback Option E without surcharging above published `TL/kWh` rules (`TR-06`).
- **Zero-energy / failed charger start (`0 Wh` CDR):** Pre-auth hold is voided (`preauthReleasedMinor = full hold`) with **zero** percentage commission captured, protecting drivers when an EVSE faults after plug-in.

---

## 4. Primary and Fallback Selection Rationale

### Primary PSP: **iyzico**
1. **Best fit for `P0-05` non-custodial split settlement:** Native Marketplace Sub-Merchant lifecycle lets each bilateral CPO (or hub settlement bucket) be onboarded as a verified sub-merchant IBAN, splitting CPO wholesale cost and platform margin at capture/approval time without the platform holding pooled funds.
2. **Mature EV pre-auth + partial capture ergonomics:** Clean REST separation between initial authorization (`preAuth`) and CDR-driven partial capture (`postAuth`), plus strong foreign 3DS2 approval rates for European tourists on the `A2`/`A4` Didim–Bodrum segments.
3. **Masterpass optionality:** iyzico natively bridges Masterpass Türkiye tokens if Phase 2 product metrics justify adding one-click Masterpass linking for domestic drivers.

### Fallback PSP: **PayTR**
1. **Independent licensed failover & commercial leverage:** Fully independent CBRT Law No. 6493 licensed Marketplace Platform with zero fixed per-transaction kuruş surcharge on published tiers, providing both active circuit-breaker failover behind `PspPort` and B2B fee negotiation leverage alongside **ParamPOS**.
2. **Full feature parity on core pilot gates:** Supports two-step pre-auth/capture, sub-merchant split payouts, 3DS2 foreign cards, and tokenized card storage.

### Why **Masterpass Türkiye** is Not Selected as Standalone Primary/Fallback
- Masterpass is a **card-on-file tokenization vault**, not a Law No. 6493 acquiring/settlement institution: it cannot execute pre-auth holds, captures, or CPO marketplace split payouts without an underlying bank VPOS or licensed PSP. It is therefore classified as `wallet_vault_only` for optional Phase 2 UX overlay on top of **iyzico** or **ParamPOS**.

---

## 5. Human Governance & Verification Commands

- **Human commercial boundary:** Requesting formal B2B merchant proposals, negotiating final basis-point tiers, completing KYB/AML onboarding, and signing PSP agreements are **human BizDev / Product Owner actions**. Once signed quotes arrive, rows in [plt-17-psp-comparison.csv](plt-17-psp-comparison.csv) remain public-safe (confidential contracted rates stay off-repo if restricted by NDA).
- **Automated validation (`Go 1.27`, zero Python per `ADR-0021`):**

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/pspshortlist ./cmd/pspshortlist-check
go run ./cmd/pspshortlist-check --spec ../docs/compliance/plt-17-psp-preauth-capture-shortlist.md ../docs/compliance/plt-17-psp-comparison.csv
```
