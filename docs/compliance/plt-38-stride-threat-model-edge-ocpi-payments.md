# PLT-38 (P1-15): STRIDE Threat Model for Edge, OCPI, Hub mTLS, Consent Gate, Key Vault (TR-18), and Payments

> **Governance & Public Repository Note.** Per [docs/index.md](../index.md), zero credentials, private keys, internal IP addresses, or personal contact details appear in this document. Every `high` and `critical` threat maps to a concrete backlog card, and Product Owner (`PO`) review status is tracked explicitly in the machine-checked register without agent self-approval (`Gate A`).

- **Card:** `PLT-38` (`[P1-15] Threat model for edge, OCPI and payments`) · **Epic:** E3 OCPI eMSP core platform and infra · **Points:** 2 · **Owner:** Architect agent
- **Related ADRs & Runbooks:** [ADR-0001](../adr/0001-translate-at-the-edge.md) (`Translate at the edge`), [ADR-0003](../adr/0003-plugcharge-port.md) (`One Plug&Charge port`), [ADR-0020](../adr/0020-turkiye-dual-region-managed-k8s-hosting.md) (`Türkiye dual-region hosting`), [plt-17-psp-preauth-capture-shortlist.md](plt-17-psp-preauth-capture-shortlist.md) (`P0-11 PSP pre-auth & capture`), `EV_PNC_infra/runbooks/hub-mtls-csr-rotation.md`, `EV_PNC_infra/envs/*/vault-partitions.tf` (`TR-18`)
- **Traceability:** `UC-PLT-39` / `PLT-FS-08` / `PLT-F47`
- **Gherkin:** `docs/pilot/acceptance/plt/47_stride_threat_model_edge_ocpi.feature`
- **WorkflowIdPattern:** `/plt/stride-threat-model/program-docs-governance/mvp-1/edge-ocpi-payments-stride/v01/publish-threat-model`
- **Machine-Checked Threat Register:** [plt-38-stride-threats.csv](plt-38-stride-threats.csv) (`tools/cmd/threatmodel-check`)

---

## 1. System Trust Boundaries & Data-Flow Architecture

The `EV_PNC` eMSP platform enforces six explicit trust boundaries across driver edge traffic, roaming protocols, consent governance, cryptographic key storage (`TR-18`), and payment settlement:

```mermaid
flowchart LR
    Driver["Driver Mobile App & EV<br/>(Untrusted Public Network)"] -->|"TB-01: OIDC RS256 + PKCE S256<br/>Per-Client Rate Limit"| Edge["API Gateway & Charger Map BFF<br/>(PLT-37)"]
    Edge --> Core["EV_PNC eMSP Core<br/>(Roaming, Sessions, Pricing)"]
    Core <-->|"TB-04: Fail-Closed Sync Check<br/>Signed Consent Receipt"| Consent["KVKK / GDPR Consent Gate<br/>(CON-04..06)"]
    Core <-->|"TB-02: OCPI 2.2.1 Token C<br/>Static Egress + CDR Verification"| CPO["Bilateral OCPI 2.2.1 CPOs<br/>(P1-04 / ROA)"]
    Core <--> HubGW["Hub Gateway & PnC Port<br/>(ADR-0001 / ADR-0003)"]
    HubGW <-->|"TB-03: Hub mTLS (Hubject OICP/OPCP)<br/>& HMAC payload-signature (GIREVE PNCP)"| Hubs["Roaming & PKI Hubs<br/>(Hubject / GIREVE)"]
    Core <-->|"TB-05: Workload Identity Leases<br/>Domain-Partitioned KMS/HSM (TR-18)"| Vault["Key Vault & KMS Partitions<br/>(TR-18 / SEC-10..12)"]
    HubGW <-->|"TB-05: Non-Exportable CSR & Signing"| Vault
    Core <-->|"TB-06: SAQ-A Tokenization<br/>HMAC Webhooks & Idempotent Capture"| PSP["Regulated Turkish PSP & e-Arsiv<br/>(P0-11 / PAY-05..06)"]
```

| Boundary ID | Boundary Name | Crossing Traffic & Principal | Mandatory Security Baseline |
| :--- | :--- | :--- | :--- |
| `TB-01-DRIVER-EDGE` | Driver Mobile/Web & Edge BFF | Public internet mobile/web requests to `/bff/v1/chargers/map` and session APIs | Keycloak `ev-pnc-drivers` OIDC (`RS256`, `PKCE S256`, refresh rotation) + per-client token-bucket rate limits (`PLT-37`) |
| `TB-02-OCPI-CPO` | Bilateral OCPI 2.2.1 CPOs | Partner CPO credentials, locations, tariffs, `START_SESSION`/`STOP_SESSION` callbacks, and late CDRs | Per-partner `Token A -> Token C` rotation, TLS 1.2+, locked session tariff snapshot verification, idempotent CDR ingestion (`ROA-12..15`) |
| `TB-03-HUB-MTLS` | Hub mTLS Identities (`Hubject` & `GIREVE`) | Hubject `OICP 2.3` / `OPCP 1.0` mTLS channels and GIREVE `OCPI` / `PNCP` signed webhooks | Dedicated client X.509 mTLS identities per hub/env, CN/SAN pinning, GIREVE `payload-signature` HMAC validation, AUP rate governors (`PLT-33`, `SEC-09`) |
| `TB-04-CONSENT-GATE` | KVKK / GDPR Consent Gate | `PCID <-> EMAID` Plug&Charge contract provisioning, OEM vehicle SoC reads, payment pre-auth consent | Synchronous fail-closed Consent Decision check, signed consent receipts, immediate CCP revocation saga, strict PII stripping (`CON-04..06`) |
| `TB5_VAULT` | Key Vault & KMS Partitions (`TR-18`) | Hub mTLS private keys, V2G/Contract signing keys, OCPI Token C secrets, PSP webhook HMAC keys | Per-domain Vault namespaces (`vault-partitions.tf`), non-exportable KMS/HSM keys, short-lived Kubernetes workload identity leases, zero secrets in git (`SEC-10..12`) |
| `TB-06-PAYMENTS-PSP` | Payments, Pre-Auth/Capture & e-Arşiv | 3DS pre-authorization, CDR-triggered capture/release, PSP webhooks, Turkish `e-Arşiv` invoicing | PCI-DSS v4 `SAQ-A` hosted tokenization (zero PAN on `EV_PNC`), HMAC + timestamp webhook verification, idempotent capture saga (`PAY-05..06`, `INV-03`) |

---

## 2. Deep-Dive Controls for Mandatory `TR-18`, Hub mTLS, and Consent Gate Domains

### 2.1 Hub mTLS Identities (`TB-03-HUB-MTLS`)
1. **Separate cryptographic identities per hub and environment:** Hubject QA vs. Production and `OICP` vs. `OPCP` endpoints never share a single leaf certificate or private key (`TM-07`, `TM-08`).
2. **Non-exportable CSR lifecycle:** Private keys are generated inside KMS/Vault (`EV_PNC_infra/runbooks/hub-mtls-csr-rotation.md`); only the PEM CSR leaves the vault boundary for Hubject/V2G CA signing.
3. **Inbound webhook authenticity:** Hubject OPCP/OICP callbacks terminate on mTLS ingress verifying the hub CA chain and expected Subject DN; GIREVE PNCP callbacks require cryptographic `payload-signature` verification before payload deserialization.

### 2.2 Fail-Closed Consent Gate (`TB-04-CONSENT-GATE`)
1. **Zero implicit Plug&Charge or telemetry processing:** Neither `EV_PNC_plugcharge` (`EMAID <-> PCID` CCP enrollment) nor `EV_PNC_telemetry` (OEM SoC adapter) executes when `EV_PNC_consent_decision` returns `DENY`, `EXPIRED`, or times out (`TM-10`).
2. **Pseudonymous roaming boundary:** Outbound Hubject/GIREVE payloads carry only pseudonymous `EMAID`/`EvcoID` and X.509 contract certificates — never driver name, national ID, phone number, email, or raw vehicle VIN (`TM-12`).
3. **Revocation propagation:** Withdrawing KVKK consent emits an outbox-backed revocation saga that revokes the active `EMAID` contract certificate in CCP/CRL and halts OEM telemetry polling (`TM-11`).

### 2.3 Key Vault & Secret Partitioning (`TR-18` / `TB5_VAULT`)
1. **Domain-isolated Vault partitions:** Provisioned in `EV_PNC_infra/envs/{dev,test,preprod,prod}/vault-partitions.tf`, separating `roaming-hubs`, `plugcharge-pki`, `payments-psp`, and `edge-oidc` secret paths (`TM-13`).
2. **Workload identity & dynamic leases:** Pods authenticate via bound Kubernetes ServiceAccount OIDC tokens and receive short-TTL leases; static secrets in Dockerfiles, ConfigMaps, or git history are blocked by `gitleaks` and CI auditors (`TM-14`).
3. **Immutable cryptographic audit log:** Every Vault/KMS sign, decrypt, and lease operation streams an attributed audit record to the read-only security sink (`TM-15`).

---

## 3. STRIDE Threat Register & High-Risk Backlog Mapping

All 18 threats in [plt-38-stride-threats.csv](plt-38-stride-threats.csv) are machine-validated by `threatmodel-check`:

| Threat ID | Trust Boundary | STRIDE | Severity | Backlog Card | Summary & Primary Control | Ref |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `TM-01` | `TB-01-DRIVER-EDGE` | **S** | `high` | `PLT-37` | Forged/alg-downgraded driver JWT -> Keycloak `RS256` + `PKCE S256` strict verification | `P1-12` |
| `TM-02` | `TB-01-DRIVER-EDGE` | **D** | `high` | `PLT-37` | Charger map BFF scraping flood -> Per-client token-bucket rate limit (`429` + `Retry-After`) & max radius | `P1-12` |
| `TM-03` | `TB-01-DRIVER-EDGE` | **E** | `medium` | `PLT-37` | Non-driver OIDC principal access -> Fail-closed `ev-driver` / `fleet-driver` role enforcement (`403`) | `P1-12` |
| `TM-04` | `TB-02-OCPI-CPO` | **S** | `high` | `ROA-12` | OCPI bootstrap Token A reuse/hijack -> Per-partner `Token C` rotation + TLS 1.2+ + egress allowlist | `P1-04` |
| `TM-05` | `TB-02-OCPI-CPO` | **T** | `high` | `ROA-14` | Tampered/replayed late CDR -> Reconcile against locked session start tariff snapshot + idempotent CDR ID | `P1-04` |
| `TM-06` | `TB-02-OCPI-CPO` | **R** | `medium` | `ROA-15` | Disputed async OCPI command/CDR -> Hash-chained OCPI exchange log with `X-Correlation-ID` | `P1-04` |
| `TM-07` | `TB-03-HUB-MTLS` | **S** | `critical` | `PLT-33` | Spoofed Hubject/GIREVE hub traffic -> Mutual TLS CN/SAN pinning + GIREVE `payload-signature` HMAC | `TR-18` |
| `TM-08` | `TB-03-HUB-MTLS` | **I** | `high` | `SEC-09` | Hub mTLS private key leak during rotation -> Non-exportable KMS/Vault CSR generation & rotation runbook | `TR-18` |
| `TM-09` | `TB-03-HUB-MTLS` | **D** | `medium` | `ROA-16` | Hubject AUP 429 lockout from polling storms -> AUP window governor, circuit breaker & cached POI snapshots | `P1-04` |
| `TM-10` | `TB-04-CONSENT-GATE` | **E** | `critical` | `CON-04` | PnC/telemetry bypasses KVKK consent -> Fail-closed synchronous Consent Decision check before CCP/OEM calls | `KVKK-GATE` |
| `TM-11` | `TB-04-CONSENT-GATE` | **R** | `high` | `CON-05` | Disputed KVKK consent state -> Signed append-only consent receipt + immediate CCP revocation saga | `KVKK-GATE` |
| `TM-12` | `TB-04-CONSENT-GATE` | **I** | `high` | `CON-06` | PII leakage across roaming hubs -> Strip PII at consent boundary; send only pseudonymous `EMAID`/`EvcoID` | `KVKK-GATE` |
| `TM-13` | `TB5_VAULT` | **E** | `critical` | `SEC-10` | Cross-service Vault secret lateral movement -> Per-domain Vault partitions & K8s workload-identity ACLs | `TR-18` |
| `TM-14` | `TB5_VAULT` | **I** | `critical` | `SEC-11` | Static PKI/signing keys leaked in env/git -> HSM/KMS non-exportable signing + short-TTL leases + `gitleaks` | `TR-18` |
| `TM-15` | `TB5_VAULT` | **R** | `medium` | `SEC-12` | Unattributed Vault decrypt/sign usage -> Append-only Vault/KMS audit stream with workload attribution | `TR-18` |
| `TM-16` | `TB-06-PAYMENTS-PSP` | **T** | `critical` | `PAY-05` | Forged/replayed PSP capture webhook -> PSP HMAC + replay window check + idempotent pre-auth/capture keys | `P0-11` |
| `TM-17` | `TB-06-PAYMENTS-PSP` | **I** | `high` | `PAY-06` | Card PAN enters `EV_PNC` backend -> Hosted PSP tokenization (`PCI-DSS v4 SAQ-A`); store opaque token only | `P0-11` |
| `TM-18` | `TB-06-PAYMENTS-PSP` | **R** | `high` | `INV-03` | Late CDR vs PSP capture drift -> Transactional CDR-to-capture saga within pre-auth ceiling + `e-Arşiv` audit | `P0-11` |

---

## 4. Product Owner Review & Automated Verification Gate

### Zero-Fabrication PO Review Policy
- Agents draft and machine-verify the STRIDE threat model, leaving `po_review_status=pending_po_review` and `po_review_ref=none` until the Product Owner records sign-off on `PLT-38` (or a `DEC` card).
- `threatmodel-check` rejects any row marked `po_reviewed` without a concrete `po_review_ref`, and `threatmodel-check --require-po-review` gates downstream production security sign-off until all rows carry verified PO approval.

### Automated Validation (`Go 1.27`, zero Python per `ADR-0021`)

```bash
cd tools
go vet ./...
go test -race -v -cover ./internal/threatmodel ./cmd/threatmodel-check
go run ./cmd/threatmodel-check --spec ../docs/compliance/plt-38-stride-threat-model-edge-ocpi-payments.md ../docs/compliance/plt-38-stride-threats.csv
```
