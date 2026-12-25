# PLT-48: Bulgaria (BG) Corridor Roaming Coverage Assessment

- **Card:** `PLT-48` (Epic E2: Roaming hubs: Hubject and GIREVE | Owner: BizDev agent | Points: 2)
- **Traceability:** `UC-PLT-22` / `PLT-FS-09` / `PLT-F81`
- **Gherkin:** `docs/pilot/acceptance/plt/81_bulgaria_corridor_coverage.feature`
- **WorkflowIdPattern:** `/plt/corridor-cpo-coverage/corridor-pilot-readiness/mvp-1/bulgaria-corridor-coverage/v01/assess-bg-corridor`
- **Machine-readable register:** `docs/pilot/plt-48-bulgaria-corridor-coverage.csv`

## 1. Executive Finding: GIREVE Bulgaria Gap

- **Confirmed:** **GIREVE** has **no Bulgaria (BG) coverage** (`bg_covered=false`).
- Relying on GIREVE alone would leave EV drivers exiting Türkiye at Kapıkule / Kapitan Andreevo with a roaming blackout across the entire Bulgarian transit corridor into Central and Western Europe.

## 2. Bulgaria Corridor Roaming Coverage via Hubject and e-clearing.net

| Hub | BG Covered | Protocol | Europe Transit Corridor Routes | Assessment |
| --- | --- | --- | --- | --- |
| **GIREVE** | No (`false`) | eMIP / OCPI | None | Confirmed zero BG coverage; used for Western/Southern EU only |
| **Hubject** | Yes (`true`) | OICP 2.3 | Kapitan Andreevo – Plovdiv – Sofia – Kalotina (E80) & Sofia – Kulata (E79) | Primary hub for BG fast-charging corridor (Eldrive, Fines, partner CPOs) + Plug & Charge path |
| **e-clearing.net** | Yes (`true`) | OCHP / OCPI | Plovdiv – Sofia – Vidin / Ruse (Danube & Central EU routes) | Secondary/complementary open hub expanding BG and Balkans coverage without single-hub lock-in |

## 3. Recommended Corridor Strategy

1. **Primary BG route:** Activate **Hubject** (OICP 2.3) first to cover the main Kapitan Andreevo – Plovdiv – Sofia – Kalotina highway spine (A4/A1/E80).
2. **Secondary / resilience:** Pair with **e-clearing.net** (OCHP/OCPI) and bilateral OCPI 2.2.1 with top BG CPOs (e.g., Eldrive) to eliminate single-hub dependency (ADR-0005).
3. **GIREVE scope:** Keep GIREVE scoped to France, Iberia, and Benelux; do not count GIREVE toward BG corridor readiness.

## 4. Automated Validation

Run from `tools/`:

```bash
go run ./cmd/bgcorridor-check ../docs/pilot/plt-48-bulgaria-corridor-coverage.csv --spec ../docs/pilot/plt-48-bulgaria-corridor-coverage.md
```
