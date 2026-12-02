# ADR-0021: Zero-Python enterprise stack guardrail across platform services, contracts, analytics, simulators, and tooling

**Status:** accepted (2026-12-02) · **Date:** 2026-12-02

**Context.** (F) Prior planning revisions (`ADR-0012 rev 0.4`, `02-tech-stack.md`) rejected Python for core runtime services (`planner`, `telemetry`) and standardized runtime services on Java 26 + Spring Boot 4.1.2 and Go 1.27 + React Native (TypeScript). (F) Despite that decision, ten supporting repositories and modules accumulated Python scripts and runtime dependencies (`EV_PNC_infra-modules`, `EV_PNC_docs`, `EV_PnC_Consent_docs`, `EV_PNC_infra`, `EV_PnC_Consent_infra`, `EV_PnC_Consent_contracts`, `EV_PNC_hub-contracts`, `EV_PNC_ocpi-model`, `EV_PNC_pilot-analytics`, and `EV_PNC_simulator`). (F) Operating Python alongside Java 26 and Go 1.27 duplicates CI build toolchains, weakens static type verification across contract validators, and diverges from the enterprise architecture skill set and security gates.

**Decision.** All EV_PNC and EV_PnC_Consent repositories SHALL eliminate Python (`*.py`, `pyproject.toml`, `requirements*.txt`, `uv.lock`, `setup-python`) under a Zero-Python enterprise stack guardrail aligned with TOGAF ADM Phase A (Architecture Vision) and Phases B–D:
1. **Java 26 + Spring Boot 4.1.2 + Gradle (Checkstyle zero-warnings gate):** Business/domain services, JSON/YAML/Avro contract validators (`EV_PnC_Consent_contracts`), and Hexagonal/DDD analytics services (`EV_PNC_pilot-analytics`, keeping `domain/**` free of Spring imports).
2. **Go 1.27 stdlib / minimal pinned dependencies:** High-throughput edge/telemetry/planner services (`EV_PNC_planner`, `EV_PNC_telemetry`), HTTP roaming protocol simulators (`EV_PNC_simulator` on distroless non-root images), OCPI code generation (`EV_PNC_ocpi-model`), hub contract fetchers (`EV_PNC_hub-contracts`), repository/IaC/documentation validators (`EV_PNC_docs`, `EV_PnC_Consent_docs`, `EV_PNC_infra`, `EV_PnC_Consent_infra`), and CI/CD governance tooling (`EV_PNC_infra-modules`).
3. **CI Enforcement:** `COPUR/EV_PNC_infra-modules` (`pnc-auditor --forbid-python=true`) SHALL fail any repository containing `*.py` files unless explicitly exempted by an accepted ADR.

**Options considered.**
- **Option A — Status quo (Python kept for docs/infra/contracts/simulator):** Lowest short-term effort, rejected because it preserves a third runtime ecosystem, bypasses Java Checkstyle / Go race detector gates, and violates enterprise stack standardization.
- **Option B — Consolidate 100% on Java 26 + Go 1.27 (chosen):** Two strategic backend toolchains matching team skills, strong compile-time checks, unified DevSecOps container scanning via `COPUR/cvedetector`, and uniform CI execution.

**Consequences.**
- Easier CI maintenance (`actions/setup-go` and `actions/setup-java`), zero Python venv/pip/uv caching overhead, and distroless/minimal runtime containers.
- Supersedes remaining Python validator/simulator allowances in `ADR-0012 rev 0.4` via `ADR-0012 rev 0.5`.
- Requires updating GitHub Actions workflows and reusable `EV_PNC_infra-modules` CI hooks across the ten repositories.

**Open.** None; tracked under TOGAF ADM migration waves 1–4.

**Sources.** `docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md`, `COPUR/EV_PNC_infra-modules`, `COPUR/cvedetector`.
