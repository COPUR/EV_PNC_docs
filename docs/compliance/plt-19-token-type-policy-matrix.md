# PLT-19: Charging Token Type and Policy Enforcement Matrix

- **Card:** `PLT-19`
- **Traceability:** `UC-PLT-26` / `PLT-FS-08` / `PLT-F29`
- **Gherkin:** `docs/pilot/acceptance/plt/29_token_type_policy_matrix.feature`
- **WorkflowIdPattern:** `/plt/token-policy-matrix/program-docs-governance/mvp-1/token-auth-policy-spec/v01/publish-token-matrix`
- **Machine-readable source:** `docs/compliance/plt-19-token-policy-matrix.csv`

## 1. Purpose

This specification defines the authoritative policy enforcement matrix for all four OCPI 2.2.1 charging token types supported on the EV_PNC platform: `RFID`, `APP_USER`, `AD_HOC_USER`, and `EMAID`.

Every CPO gateway, eMSP authorization service, and mobile/driver-facing channel MUST enforce the whitelist rule, authorizing authority, policy check point, offline behaviour, and driver-facing block message defined below.

## 2. Token Type & Policy Enforcement Matrix

| Token Type | OCPI `whitelist` | Who Authorizes | Where Policies Are Checked | Offline Behaviour |
| --- | --- | --- | --- | --- |
| `RFID` | `ALLOWED_OFFLINE` | eMSP online / CPO local cache when offline | eMSP authorize API (online) + CPO local list cap | Allow start via CPO local whitelist cache with kWh/time cap; reconcile on reconnect |
| `APP_USER` | `NEVER` | eMSP online (`StartSession` command) | eMSP pre-start policy engine before `StartSession` | Reject start; app requires live eMSP connectivity and active policy check |
| `AD_HOC_USER` | `NEVER` | Payment gateway + CPO/eMSP real-time pre-auth | Pre-auth payment & tariff policy check at edge | Reject start; payment pre-authorization cannot be verified offline |
| `EMAID` | `ALLOWED` | Hubject / eMSP online (ISO 15118 contract cert) | eMSP authorize API + contract certificate OCSP | Allow only if CPO holds valid cached contract cert + offline policy; else reject |

## 3. Offline Behaviour Rules

1. **`RFID` (`ALLOWED_OFFLINE`):** When the charger or CPO backend cannot reach the eMSP, the CPO MAY authorize the session against its synced local whitelist cache, bounded by configured offline kWh and duration caps. The resulting CDR is reconciled on reconnect.
2. **`APP_USER` (`NEVER`):** Remote app starts MUST NOT be whitelisted or authorized offline. If eMSP connectivity is unavailable, the start is rejected fail-closed.
3. **`AD_HOC_USER` (`NEVER`):** Ad-hoc guest payment sessions require live payment gateway pre-authorization and tariff disclosure validation. Offline starts are rejected fail-closed.
4. **`EMAID` (`ALLOWED`):** Plug & Charge sessions authorize online via Hubject/eMSP with ISO 15118 contract certificate OCSP/CRL checks. Offline start is permitted only when the CPO holds a valid, non-expired cached contract certificate and an explicit offline policy permits it; otherwise reject fail-closed.

## 4. Driver-Facing Messages When a Policy Blocks a Start

When any policy rule blocks a charging start, the platform returns a stable machine-readable reason code paired with a plain-language driver-facing message. Messages MUST NOT expose stack traces, internal service names, secrets, or raw personal data.

| Token Type | Reason Code | Driver-Facing Message |
| --- | --- | --- |
| `RFID` | `POLICY_BLOCK_RFID` | Charging cannot start with this RFID card because an account or site policy blocks this session. Check your account status in the app or contact support. |
| `APP_USER` | `POLICY_BLOCK_APP_USER` | Charging cannot start from the app because your account or charger policy does not allow this session. Review your plan limits in the app or contact support. |
| `AD_HOC_USER` | `POLICY_BLOCK_AD_HOC` | Charging cannot start because ad-hoc payment or tariff policy verification failed. Please retry with another payment method or contact station support. |
| `EMAID` | `POLICY_BLOCK_EMAID` | Plug & Charge could not start because your contract certificate or charging policy blocked this session. Use the app or RFID card, or contact your eMSP. |

## 5. Automated Validation

Run the Go validator from `tools/`:

```bash
go run ./cmd/tokenpolicy-check ../docs/compliance/plt-19-token-policy-matrix.csv --spec ../docs/compliance/plt-19-token-type-policy-matrix.md
```
