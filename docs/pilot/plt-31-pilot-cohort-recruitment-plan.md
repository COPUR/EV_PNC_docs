# PLT-31: Pilot Cohort Recruitment and Statistical Sample-Size Plan

- **Card:** `PLT-31` (Epic E6 | Iteration I2 | Points 3 | Owner: Data agent)
- **Traceability:** `UC-PLT-32` / `PLT-FS-09` / `PLT-F40`
- **Gherkin:** `docs/pilot/acceptance/plt/40_pilot_cohort_recruitment_plan.feature`
- **WorkflowIdPattern:** `/plt/pilot-cohort-recruitment/corridor-pilot-readiness/mvp-1/cohort-sample-size-plan/v01/publish-recruitment-plan`
- **Machine-readable table:** `docs/pilot/plt-31-cohort-sample-size.csv`

## 1. Minimum Trips per KPI and per Family

Using Cochran's sample-size formula ($n = \lceil Z^2 \cdot p(1-p) / E^2 \rceil$, conservative $p = 0.5$, 95% confidence $Z = 1.96$) for a stated margin of error:

| KPI | Family | Confidence | Margin of Error | Minimum Trips | Peak-Window Share |
| --- | --- | --- | --- | --- | --- |
| `KPI-1-PNC-SUCCESS` | `ROA` | 95% | ±5.0% | 385 | 35% |
| `KPI-2-GUEST-CONVERSION` | `NAV` | 95% | ±5.0% | 385 | 30% |
| `KPI-3-WAIT-TIME-REDUCTION` | `TEL` | 95% | ±4.0% | 601 | 40% |
| `KPI-4-CONSENT-DECISION-LATENCY` | `CON` | 95% | ±3.0% | 1068 | 30% |
| `KPI-5-CDR-RECONCILIATION` | `PLT` | 95% | ±5.0% | 385 | 25% |

## 2. Recruitment Channels & KVKK Consent Route

To close the v1 acquisition gap, the pilot recruits drivers across five concrete Turkish EV channels:
1. **EV owner communities** (national EV forums, Telegram/WhatsApp corridor groups, regional clubs).
2. **Rental fleets** (airport and intercity EV rental partners operating on the pilot highway corridor).
3. **Togg owner groups** (T10X owner clubs with high intercity fast-charging frequency).
4. **ZES users** (opt-in invitations via partner corridor stations and community outreach).
5. **Trugo users** (opt-in invitations targeting high-power DC highway corridor drivers).

**Consent route:** Every recruited participant completes an explicit **KVKK** opt-in consent flow in the pilot onboarding app (or e-Devlet consent bridge when enabled) BEFORE any trip telemetry, charging session, or KPI attribution is recorded. Consent is revocable at any time and enforced within 15 minutes.

## 3. Peak-Window Sampling and Coverage

- **Peak windows:** Friday 15:00–22:00, Saturday 09:00–15:00, Sunday 14:00–22:00, and national holiday travel peaks on the Istanbul–Ankara / Istanbul–Izmir corridors.
- **Coverage guardrail:** At least 25%–40% of trips per KPI (as specified in `plt-31-cohort-sample-size.csv`) MUST be sampled during peak windows so queue/wait-time and congestion behaviour are measured under real load rather than off-peak averages.

## 4. Automated Validation

Run from `tools/`:

```bash
go run ./cmd/cohortplan-check ../docs/pilot/plt-31-cohort-sample-size.csv --spec ../docs/pilot/plt-31-pilot-cohort-recruitment-plan.md
```
