# ADR-0026: Use one repository per EV PnC bounded context

**Status:** accepted (2026-12-30) · **Date:** 2026-12-30

**Context.** (F) The CON family uses a single planning board, while EV PnC implementation and maintenance follow domain-driven bounded contexts. (F) Consent already has repositories named `EV_PnC_Consent_<part>`. Other contexts use older names such as `EV_PNC_invoicing`, `EV_PNC_planner`, `EV_PNC_payments`, `EV_PNC_ocpi-emsp` and `EV_PNC_telemetry`. (F) Protocol schemas and contracts are spread across `EV_PnC_Consent_contracts`, `EV_PNC_ocpi-model` and `EV_PNC_hub-contracts`. (F) The orchestrator and Gate A match repository names exactly, and an unregistered repository cannot receive approved work. (F) CON-78 is delivering an eMSP mapping change, with a follow-up that refers to `EV_PnC_Consent_contracts`.

**Decision.** Keep one CON board and maintain each bounded context in its own hexagonal Java 25 repository, created only when that context receives its first real build card.

## Contexts and repositories

| Context | Existing default repository | Other existing repositories |
|---|---|---|
| Consent | `EV_PnC_Consent_registry` | `EV_PnC_Consent_decision`, `EV_PnC_Consent_contracts`, `EV_PnC_Consent_testkit`, `EV_PnC_Consent_infra`, `EV_PnC_Consent_docs` |
| Invoicing | `EV_PNC_invoicing` | none |
| Navigation | `EV_PNC_planner` | none |
| Payments | `EV_PNC_payments` | none |
| Roaming | `EV_PNC_ocpi-emsp` | `EV_PNC_hub-gateway`, `EV_PNC_hub-contracts` |
| Security | none | none |
| Telemetry | `EV_PNC_telemetry` | `EV_PNC_pilot-analytics` |
| Products | none | none |
| Shared | `EV_PNC_docs` | `EV_PNC_infra`, `EV_PNC_infra-modules`, `EV_PNC_ocpi-model`, `EV_PNC_simulator`, `EV_PNC_loyalty` |

1. New context repositories are named `EV_PnC_<Context>_<part>`, for example `EV_PnC_Security_service`. Do not create empty repositories in advance.
2. Existing repositories remain in place under their current names. This decision does not rename, archive or delete any repository.
3. A small context may start as a module inside an existing registered repository, as a modular monolith. The module still has its own domain, application and adapter packages and communicates with other contexts only through ports and contracts. Split it into its own repository when load, release frequency or ownership justifies it.
4. **Every newly created `EV_PnC_<Context>_*` repository must be registered in Gate A and the orchestrator in the same change that introduces it**, before any card targets it. Register the shared `EV_PnC_contracts` repository the same way. The registration is `repos` and `ev_pnc.contexts` in `config/orchestrator.yaml`, `CANONICAL_REPO_MAP["CON"]` and `DEFAULT_CONTEXTS` in COPUR/chief-orchestrator, plus the deployed configuration.
5. Cards on the CON board carry a `Context` field and a `repo:<repository>` label. Cards moved from older boards keep their `src:<board>` labels. An explicit `Repository:` can select another registered repository of the same context. Existing cards without context metadata keep their previous routing.
6. Each repository owns a default `CODEOWNERS` entry and releases independently with semantic versioning. Services use Java 25 and a hexagonal layout: `domain`, `application` with ports, and `adapters`. This replaces only the Java version specified by [ADR-0021](0021-zero-python-enterprise-stack-guardrail.md) for new and adapted context services. ADR-0021's prohibition of Python remains in force. Existing repositories adopt the standard in separate changes, without interrupting in-flight work.

## Shared contracts

Create a separate shared repository, **`EV_PnC_contracts`**. It holds:

- the OCPI 2.2.1, OCPP and ISO 15118 schemas, respecting the licences of the upstream specifications;
- cross-context API contracts (OpenAPI) and event contracts (AsyncAPI);
- shared-kernel value objects, such as money, foreign-exchange rates and identifiers.

Proposed layout:

```text
protocols/ocpi/2.2.1/
protocols/ocpp/
protocols/iso15118/
openapi/
asyncapi/
kernel/
src/main/java/com/evpnc/kernel/
tests/consumers/
```

`EV_PnC_contracts` publishes semantic versions from an initial `0.1.0`. Consumers depend on a released version and do not copy schemas. Removing or incompatibly changing a contract requires a major version. Every consuming context adds consumer contract tests, and the contracts release must run them. CODEOWNERS assigns the repository to the shared platform owner, and a contract change is reviewed by each consuming context before merge.

**Why a new repository rather than renaming `EV_PnC_Consent_contracts`:** `EV_PnC_Consent_contracts` contains Consent-specific APIs, events and Pact tests, and Consent consumers depend on it. Renaming it would give Consent's contracts a misleading shared name and change the identifier used by those consumers and by CON-78's follow-up. GitHub redirects do not update the orchestrator's exact repository registrations or pinned dependency coordinates. A separate repository leaves every existing repository, consumer and in-flight order unchanged, and gives all contexts neutral ownership. The cost is a gradual migration of shared schemas.

Migration steps for the shared contracts work:

1. Create the public `EV_PnC_contracts` repository and register it before any card targets it.
2. Add the shared kernel and the initial protocol and cross-context contracts, with `pii` annotations and consumer contract tests.
3. Publish the first version. Move shared OCPI, OCPP, ISO 15118 and cross-context contracts from the existing shared sources into subsequent versions.
4. Migrate consumers one at a time. Leave the previous repositories available during the transition. Consent-specific contracts stay in `EV_PnC_Consent_contracts`.
5. Do not rename any existing repository. In particular, no existing repository is renamed while CON-78's pull request is open.

## Telemetry and machine learning

Telemetry is its own bounded context. It anonymizes personal data at the Telemetry edge, before data leaves the context. Machine-learning consumers read telemetry only through a separate ML port and adapter, never from Telemetry's storage or internal services. Every schema field that carries personal data is marked with the boolean `pii: true`.

## Continuous integration

All EV PnC repositories call the reusable workflows `.github/workflows/reusable-context-ci.yml` and `.github/workflows/reusable-context-release.yml` in COPUR/EV_PNC_infra-modules. Runners use the existing `CI_RUNNER` and `CI_RUNNER_LABELS` variables, with GitHub-hosted runners as the fallback. No new self-hosted runner is required.

Follow the [repository template checklist](../templates/context-repo-checklist.md).

**Options considered.**

- **A monorepo for all contexts.** Simpler atomic changes, but it couples releases and ownership across contexts.
- **Rename `EV_PnC_Consent_contracts` to `EV_PnC_contracts`.** Preserves one repository's history, but disrupts Consent consumers and requires coordinated orchestrator changes.
- **Create every context repository immediately.** Creates unused repositories before there is build work.

**Consequences.** Contexts can evolve, release and be maintained independently. Cross-context changes need versioned contracts and consumer tests. Each new repository adds a registration step. Existing repositories need separate adoption changes to Java 25 and the shared CI.

**Open.** The platform architecture role creates and populates `EV_PnC_contracts` as described above. Each context's owning squad adopts the checklist for its existing repositories.

**Sources.** Product owner's repository-structure decision, 2026-12-30; [ADR-0021](0021-zero-python-enterprise-stack-guardrail.md); COPUR/EV_PNC_infra-modules `context-standard/README.md`; COPUR/chief-orchestrator `docs/architecture/ev-pnc-context-registry.md`.
