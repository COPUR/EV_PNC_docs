# ADR-0024: Portfolio Compiler & Serverless Python Boundary (ADR-0021 Amendment Decision)

**Status:** proposed (Decision Needed — Human Approval Required) · **Date:** 2026-12-02

**Context.** `ADR-0021` enforces a Zero-Python enterprise stack guardrail (`Java 26 + Spring Boot 4.1.2`, `Go 1.27`, `React Native / TypeScript`) across all EV Plug&Charge and Consent repositories (`20/20` compliant with `0` `.py` files). Two adjacent COPUR repositories observed by `enterprise-architecture-observer` still contain Python files:
1. `COPUR/COPUR` (`COPUR-portfolio`): `scripts/build-portfolio.py`, `scripts/portfolio_compiler/*`, and `tests/test_*.py` (Python 3 stdlib compiler generating SSOT `README.md`, `PROJECTS.md`, `docs/index.html`, and `briefs/*`).
2. `COPUR/daily-ev-news-serverless-go`: archived reference scripts (`16` `.py` files) alongside the active Go 1.27 AWS Lambda runtime.

Until this architectural decision is accepted by the Product Owner / Enterprise Architect, `enterprise-architecture-observer` keeps `ZeroPythonReq = true` (fail-closed, displaying `22/24` compliant).

**Options Considered.**
- **Option A — Time-Bounded ADR-0021 Amendment:** Grant an explicit, time-boxed tooling exemption (expiry `2026-Q2`) limited strictly to offline static SSOT build tooling (`COPUR/COPUR`) and archive reference directories (`daily-ev-news-serverless-go`), forbidding any Python runtime in production workloads or EV PnC/Consent repositories.
- **Option B — Go 1.27 Port (Full Zero-Python Portfolio):** Port `COPUR/COPUR` `scripts/build-portfolio.py` (`portfolio_compiler` + unit tests + `VAL-01..VAL-09`) to **Go 1.27 stdlib** (`cmd/portfolio-compiler`) and archive/remove legacy `.py` files in `daily-ev-news-serverless-go`.

**Decision Required.** Product Owner / Enterprise Architect to select **Option A** or **Option B** on the Draft PR before status transitions to `accepted`.
