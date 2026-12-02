# ADR-0024: Portfolio Compiler & Serverless Python Boundary (ADR-0021 Amendment Decision)

**Status:** accepted (2026-12-02 · Approved by Ali Çopur) · **Date:** 2026-12-02

**Context.** `ADR-0021` enforces a Zero-Python enterprise stack guardrail (`Java 26 + Spring Boot 4.1.2`, `Go 1.27`, `React Native / TypeScript`) across all EV Plug&Charge and Consent repositories (`20/20` compliant with `0` `.py` files). Two adjacent COPUR repositories observed by `enterprise-architecture-observer` still contain Python files:
1. `COPUR/COPUR` (`COPUR-portfolio`): `scripts/build-portfolio.py`, `scripts/portfolio_compiler/*`, and `tests/test_*.py` (Python 3 stdlib compiler generating SSOT `README.md`, `PROJECTS.md`, `docs/index.html`, and `briefs/*`).
2. `COPUR/daily-ev-news-serverless-go`: archived reference scripts (`16` `.py` files) alongside the active Go 1.27 AWS Lambda runtime.

Until both Go 1.27 ports merge (and automatically after exemption expiry), `enterprise-architecture-observer` maintains `ZeroPythonReq = true` fail-closed visibility (`22/24` compliant until port completion).

**Decision (Accepted — Full Go 1.27 Port + Time-Boxed <=30-Day Transition Exemption, No Permanent Exception).**
- **Mandatory Go 1.27 Port (`COPUR/COPUR` & `COPUR/daily-ev-news-serverless-go`):** Port `COPUR/COPUR` (`scripts/build-portfolio.py`, `scripts/portfolio_compiler/*`, unit tests, `VAL-01..VAL-09`) to **Go 1.27 stdlib** (`cmd/portfolio-compiler`), and port/replace the 7 remaining `.py` scripts in `COPUR/daily-ev-news-serverless-go` (`scripts/api_catalogue/*`, `download_pinned_plantuml.py`, `verify_artifacts.py`, `test_verify_artifacts.py`, `verify_svg_change_policy.py`) with Go 1.27 equivalents.
- **Strict 30-Day Transition Exemption (`expires 2027-01-01`):** A temporary, non-renewable **maximum 30-day** grace window applies solely while both Go 1.27 ports are implemented and verified. **No permanent Python exception is granted.** Upon reaching `2027-01-01` or earlier port completion, any `.py` files remaining in either repository become blocking gate failures (`Zero-Python: 24/24`).

**Consequences.** Preserves the strict Zero-Python architecture bar across the entire portfolio while providing an explicit, auditable 30-day migration runway (`<= 2027-01-01`).
