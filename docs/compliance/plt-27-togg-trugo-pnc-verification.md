# PLT-27 (TR-11): Togg and Trugo ISO 15118 Plug&Charge & Hubject V2G PKI Verification

> **Public repository note.** Per [docs/index.md](../index.md), confidential OEM/CPO NDA material, private outreach threads, and personal contact details remain off-repo in the Product Owner's private archive. Every determination below carries an explicit evidence label: **F** (sourced fact / verified bench test), **K** (Product Owner input to verify), **I** (architectural inference from public OEM/CPO documentation), or **U** (unknown / pending written external reply or test).

- **Card:** `PLT-27` (`[TR-11] Togg and Trugo: is AutoCharge ISO 15118 Plug&Charge? Are Togg WMI and provisioning certificates in the Hubject PCP? Do Trugo EVSEs trust Hubject V2G roots?`) · **Epic:** E4 Plug&Charge, payments and policy · **Iteration:** I2 · **Points:** 3 · **Owner:** Architect agent
- **Gate Dependency:** Feeds **Gate K3** (`Koridor üzerinde ISO 15118-2 destekli EVSE ve araç durumu`: `>= 20 EVSE ve Togg/Trugo için yazılı teyit (TR-11)` in [go-no-go.md](../pilot/go-no-go.md))
- **Related ADRs & Specs:** [ADR-0003](../adr/0003-plugcharge-port.md) (`One Plug&Charge port, two ecosystem adapters`), [ADR-0019](../architecture/vehicle-integration/adr/0019-vehicle-integration-and-digital-key.md) (`Vehicle integration and digital key`), [01-oem-interface-analysis.md](../architecture/vehicle-integration/01-oem-interface-analysis.md) §3 (`Togg T10X`), [tr-03-provider-id-and-emaid-prefix.md](tr-03-provider-id-and-emaid-prefix.md) (`K5` EMAID prefix)
- **Traceability:** `UC-PLT-21` / `PLT-FS-08` / `PLT-F36`
- **Gherkin:** `docs/pilot/acceptance/plt/36_togg_trugo_pnc_verification.feature`
- **WorkflowIdPattern:** `/plt/pnc-pki-readiness/program-docs-governance/mvp-1/togg-trugo-pnc-check/v01/verify-togg-trugo-pnc`
- **Machine-Checked Evidence Register:** [plt-27-togg-trugo-pnc-evidence.csv](plt-27-togg-trugo-pnc-evidence.csv) (`tools/cmd/toggtrugo-check`)

---

## 1. Executive Summary & Pilot Plug&Charge Promise Guardrail

1. **`TR11-Q1-AUTOCHARGE` — Is Togg/Trugo AutoCharge (`Tak ve Çalıştır`) ISO 15118 Plug&Charge?**
   **Written Technical Answer: No (`I`, pending `F` written/PCAP confirmation for parallel ISO 15118-2 capability).** Trugo's commercial *"Tak ve Çalıştır"* (`AutoCharge`) feature rolled out for Togg `T10X` (firmware `v1.7.2+`) and `T10F` (`v2.0+`) is an operator-bound **DIN 70121 / EVCCID MAC-address AutoCharge** workflow paired inside the closed Trumore/Trugo app ecosystem. It **does not** install or present third-party eMSP **ISO 15118-2 X.509 Contract Certificates (`EMAID`)** over TLS (`CertificateInstallationReq` / `PaymentDetailsReq` / `AuthorizationReq`), so a neutral external eMSP (`EV_PNC`) cannot trigger Trugo AutoCharge via Hubject OPCP or GIREVE PNCP contract pools. Whether Togg vehicle firmware and Trugo DC chargers *separately* enable standard ISO 15118-2 EIM/PnC TLS handshakes for third-party contract certificates remains unconfirmed externally (`U`).
2. **`TR11-Q2-TOGG-PCP` — Are Togg's WMI (`NL1`) and OEM Provisioning Certificates (`PCID`s) enrolled in the Hubject Provisioning Certificate Pool (`PCP`)?**
   **Written Baseline & Status: Togg WMI is `NL1` (`F`); Hubject PCP enrollment is unconfirmed (`U` / `pending`).** Under ISO 3779, Türkiye's assigned WMI range includes `NL`–`NR`, and **Togg's 3-character World Manufacturer Identifier is `NL1`** (Türkiye'nin Otomobili Girişim Grubu). Neither Hubject nor Togg publishes an unauthenticated public directory of OEM Sub-CAs and `PCID` ranges loaded in the Hubject `PCP` (or bridged to GIREVE `PNCP`). Written verification from Hubject (`OPCP` onboarding / technical query) or Togg OEM engineering — or a live sandbox `getProvisioningCertificate` lookup for a consenting test Togg `PCID` — is required before moving `pcp_enrolled` from `unknown` to `yes` or `no`.
3. **`TR11-Q3-TRUGO-V2G-ROOT` — Do Trugo DC EVSEs trust Hubject V2G Root CAs?**
   **Written Baseline & Status: Unconfirmed externally (`U` / `pending`).** Trugo operates high-power DC chargers across the İstanbul–Bodrum corridor (`M` and `A1`–`A4`), but Trugo is not publicly listed on Hubject intercharge (`ADR-0005` records ZES as the primary Turkish CPO on Hubject; Trugo is tracked under bilateral OCPI / Turkish roaming platforms in `PLT-26`). Even where DC hardware supports ISO 15118-2 PLC (`SLAC` + `SECC`), third-party Plug&Charge fails with `pool not reachable` or TLS handshake rejection (`CP-PNC-002`) unless Trugo's SECC trust store installs the **Hubject V2G Root CA** (and OCSP/CRL + CPS/CCP lookup path).
4. **Mandatory Gate K3 & Pilot Promise Rule (`No Plug&Charge Promise Without K3`):**
   - This verification register **feeds Gate K3 directly** (`k3_feeds=yes` across all three checks).
   - While any of `TR11-Q1-AUTOCHARGE`, `TR11-Q2-TOGG-PCP`, or `TR11-Q3-TRUGO-V2G-ROOT` is unconfirmed (`U`/`I`) — or if confirmed negative (`no`) — **`pilot_pnc_promise` is strictly `prohibited`**.
   - **Zero customer or partner material, app onboarding screen, or pilot LOI may promise ISO 15118 Plug&Charge on Togg vehicles or Trugo chargers** until Gate K3 passes (`>= 20` verified corridor ISO 15118-2 EVSEs + written/tested `F` confirmation). In the interim, Togg drivers and Trugo corridor stops are served via **bilateral OCPI 2.2.1 (`PLT-26`)** and **`AD_HOC_USER` guest charging (`NAV-2` / `ADR-0006`)** with manual or in-car projection SoC (`ADR-0019`).

---

## 2. Protocol & PKI Comparison: Trugo AutoCharge vs. ISO 15118-2 Plug&Charge

| Dimension | Trugo AutoCharge (*"Tak ve Çalıştır"*) | ISO 15118-2 Plug&Charge (`ADR-0003` Target) | Architectural Consequence for `EV_PNC` | Label |
| :--- | :--- | :--- | :--- | :--- |
| **Vehicle Identifier** | PLC/SECC `EVCCID` (6-byte MAC-derived hex ID over `DIN 70121` / `ISO 15118` SLAC/SessionSetup) | Hardware-protected **OEM Provisioning Certificate (`PCID`)** + eMSP **Contract Certificate (`EMAID`)** | Static `EVCCID` lacks cryptographic signature and cannot cross eMSP boundaries safely without bilateral MAC sharing. | **F** |
| **Enrollment Flow** | One-time vehicle pairing inside proprietary **Trugo / Trumore** mobile account (*Araçlarım*) | Out-of-band `EMAID` ↔ `PCID` binding in eMSP (`EV_PNC_plugcharge`) → signed contract placed in **CCP** (`Hubject OPCP` / `GIREVE PNCP`) → installed on first `CertificateInstallationReq` | Neutral eMSPs rely on CCP/CPS standards (`ADR-0003`), not proprietary CPO app account linking. | **I** |
| **Transport & Auth Security** | Application-layer MAC lookup on CPO backend (no V2G TLS leaf contract signature) | Mandatory **V2G TLS 1.2+** (`ISO 15118-2`) anchored in **V2G Root CA** + ECDSA challenge-response (`PaymentDetailsReq` / `AuthorizationReq`) | Requires Trugo EVSE SECC trust store to hold the active V2G Root CA (`TR11-Q3-TRUGO-V2G-ROOT`). | **F** |
| **Multi-CPO Portability** | Closed to Trugo (or bilateral networks explicitly sharing the static `EVCCID` table) | Portable across any CPO querying the reachable **Contract Certificate Pool (`CCP`)** (`Gate K2`) | AutoCharge at Trugo **does not** satisfy `Gate K2` or `Gate K3` ISO 15118-2 Plug&Charge criteria. | **F** |

---

## 3. TR-11 Verification Matrix & Gate K3 Feed

Machine-checked rows live in [plt-27-togg-trugo-pnc-evidence.csv](plt-27-togg-trugo-pnc-evidence.csv):

| Check ID | Question | WMI | Baseline Technical Finding | PCP / V2G Trust State | Status | Label | Feeds K3 | Pilot PnC Promise |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `TR11-Q1-AUTOCHARGE` | Is Togg/Trugo AutoCharge (`Tak ve Çalıştır`) ISO 15118-2 Plug&Charge? | `NL1` | `evccid_mac_autocharge_not_iso15118_pnc` — AutoCharge is MAC/`EVCCID`-based; standalone ISO 15118-2 PnC mode unconfirmed | `not_applicable` | `assessed_public_baseline` | **I** | `yes` | `prohibited` |
| `TR11-Q2-TOGG-PCP` | Are Togg WMI (`NL1`) and OEM provisioning certificates (`PCID`s) in Hubject `PCP`? | `NL1` | `pending_hubject_pcp_and_oem_confirmation` — WMI `NL1` verified (`ISO 3779`); OEM Sub-CA & `PCID` presence in Hubject PCP awaits written reply/lookup | `pcp_enrolled=unknown` | `pending` | **U** | `yes` | `prohibited` |
| `TR11-Q3-TRUGO-V2G-ROOT` | Do Trugo corridor DC EVSEs trust Hubject V2G Root CAs? | `NL1` | `pending_trugo_evse_pki_confirmation` — SECC TLS V2G Root CA trust store & CCP/CPS reachability await Trugo reply or bench test | `v2g_root_trusted=unknown` | `pending` | **U** | `yes` | `prohibited` |

---

## 4. Reproducible Field / Bench Verification Protocol (To Close `U` → `F`)

Because agents never fabricate OEM/CPO replies or contact external parties autonomously, closing `TR11-Q1..Q3` to `confirmed` (`evidence_label=F`) requires **either** dated written answers archived by the Product Owner / BizDev lead **or** an instrumented bench/corridor test executed under human supervision:

```mermaid
flowchart TD
    Start["TR-11 Verification Execution<br/>(Human-Led Inquiry or Bench Test)"] --> Q1["Q1: Confirm AutoCharge vs ISO 15118-2<br/>Written Trugo/Togg reply OR CCS PLC capture<br/>(SupportedAppProtocolReq / PaymentServiceSelectionReq)"]
    Start --> Q2["Q2: Query Hubject OPCP / Togg OEM<br/>Verify WMI NL1 OEM Sub-CA & PCID enrollment<br/>in Hubject PCP (or PNCP interop pool)"]
    Start --> Q3["Q3: Verify Trugo EVSE SECC TLS Trust<br/>Written Trugo reply OR ISO 15118-2 TLS handshake test<br/>presenting Hubject V2G Root-chained SECC cert"]

    Q1 --> Eval{"All 3 checks confirmed (F)<br/>with ISO 15118-2 + PCP=yes + V2G=yes?"}
    Q2 --> Eval
    Q3 --> Eval

    Eval -->|"Yes + >=20 Corridor EVSEs"| K3Green["Gate K3 Togg/Trugo Input: READY<br/>Pilot PnC Promise: conditional_on_k3<br/>(Still gated on K2, K4, K5)"]
    Eval -->|"No or Any Check Pending"| K3Hold["Gate K3 Togg/Trugo Input: HOLD / NO-GO<br/>Pilot PnC Promise: PROHIBITED<br/>Serve Togg/Trugo via OCPI 2.2.1 & Guest Flow"]
```

### Closure Rules Enforced by `toggtrugo-check` (Zero-Fabrication Gate)

1. **Mandatory canonical checks:** All three check IDs (`TR11-Q1-AUTOCHARGE`, `TR11-Q2-TOGG-PCP`, `TR11-Q3-TRUGO-V2G-ROOT`) must be present with `wmi_code=NL1` (`^[A-Z0-9]{3}$`), `k3_feeds=yes`, valid ISO-8601 `updated_date` (`YYYY-MM-DD`), and zero personal e-mail addresses in either CSV or Markdown.
2. **Zero-fabrication evidence rule:** Any row with `evidence_label=F` or `verification_status=confirmed` must carry `evidence_label=F` and a non-empty `evidence_ref` (not `none`) pointing to the off-repo archive ID or bench test report ID.
3. **Fail-closed pilot promise guardrail:** `pilot_pnc_promise` **must** equal `prohibited` on every row unless all three checks are `confirmed` with `evidence_label=F`, `technical_finding=iso15118_2_pnc_supported`, `pcp_enrolled=yes` on `TR11-Q2-TOGG-PCP`, and `v2g_root_trusted=yes` on `TR11-Q3-TRUGO-V2G-ROOT` (in which case `conditional_on_k3` is permitted, still subject to corridor `>= 20 EVSE` count and blocking gates `K2`/`K4`/`K5`).

---

## 5. Human Outreach Checklist & Automated Verification Commands

### Human-Led Questions for Hubject, Togg, and Trugo (`PO / BizDev / Architect`)
- **To Hubject (`OPCP` technical onboarding, supplementing Hubject Q12 in `go-no-go.md`):** *"Are Togg (`WMI: NL1`, models `T10X` and `T10F`) OEM Provisioning Sub-CAs and vehicle `PCID`s currently enrolled and active in the Hubject Provisioning Certificate Pool (`PCP`), and are they reachable via the Hubject–GIREVE Plug&Charge interoperability bridge?"*
- **To Trugo Engineering / Roaming (`PLT-25` / `PLT-26` outreach):** *"Beyond EVCCID/MAC AutoCharge (`Tak ve Çalıştır`), do Trugo corridor DC EVSEs enable `ISO 15118-2` `Contract` authentication (`TLS` + `CertificateInstallation` / `PaymentDetails`) with the **Hubject V2G Root CA** installed in the SECC trust store, and how many corridor EVSEs on `M` and `A1`–`A4` have this active today (`K3`)?"*
- **To Togg Vehicle Connectivity / Charging (`ADR-0019` partnership track):** *"Do production `T10X` (`v1.7.2+`) and `T10F` (`v2.0+`) vehicles ship factory-provisioned `ISO 15118-2` OEM Provisioning Certificates (`PCID`s) enabled for third-party eMSP `Contract Certificate` installation?"*

### Automated Validation (`Go 1.27`, zero Python per `ADR-0021`)

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/toggtrugo ./cmd/toggtrugo-check
go run ./cmd/toggtrugo-check --spec ../docs/compliance/plt-27-togg-trugo-pnc-verification.md ../docs/compliance/plt-27-togg-trugo-pnc-evidence.csv
```

Pass `--require-k3` to `toggtrugo-check` when gating a release or pilot marketing claim that promises Togg/Trugo ISO 15118 Plug&Charge (expected to exit non-zero while external `F` confirmations remain `pending`).
