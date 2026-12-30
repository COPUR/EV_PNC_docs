# EV PnC context repository template checklist

Use this checklist when the first real build card creates `EV_PnC_<Context>_<part>`, and when an existing repository adopts [ADR-0026](../adr/0026-context-per-repository-standard.md).

## Registration

- [ ] Confirm that the context has a real build card and that splitting is justified rather than hosting a module in an existing repository.
- [ ] Register the repository in the orchestrator and Gate A in the same change that introduces it: `repos`, `ev_pnc.contexts`, `CANONICAL_REPO_MAP["CON"]` and `DEFAULT_CONTEXTS`, and apply it to the deployed configuration.
- [ ] Verify registration from the COPUR/chief-orchestrator checkout:

```sh
PYTHONPATH=src python -m orchestrator.ev_pnc_registry --config config/orchestrator.yaml --new-repo COPUR/EV_PnC_<Context>_<part>
```

- [ ] Set the card's `Context` field and add `repo:EV_PnC_<Context>_<part>`. Preserve existing `src:` labels.

## CODEOWNERS

- [ ] Add `.github/CODEOWNERS` with a default owner for `*`. Use role-based accounts or teams where available; add later, more specific rules for individual paths.

```text
# Owning squad: Payments
* @COPUR
```

- [ ] Record the owning squad in a comment, as above. The shared contracts repository is owned by the shared platform group, and consuming contexts review changes that affect them.

## Hexagonal skeleton

- [ ] Use Java 25, committed Gradle wrapper (or Maven), and the following structure. Do not add Python (ADR-0021).

```text
src/main/java/com/evpnc/<context>/
  domain/                 entities, value objects and domain rules
  application/            use cases
  application/ports/      inbound and outbound ports
  adapters/inbound/       HTTP, messaging and other entry points
  adapters/outbound/      persistence, external services and publishing
src/test/java/com/evpnc/<context>/
```

```groovy
java {
    toolchain {
        languageVersion = JavaLanguageVersion.of(25)
    }
}
```

- [ ] Domain does not depend on application, adapters or infrastructure frameworks. Application depends on domain and ports. Adapters implement or call ports.
- [ ] A modular monolith repeats this structure under each context's own package.
- [ ] Telemetry anonymizes data in its edge adapter and exposes a separate ML port and adapter. ML has no direct access to Telemetry storage.

## Shared CI

- [ ] Copy `context-standard/templates/ci.yml` and `context-standard/templates/release.yml` from COPUR/EV_PNC_infra-modules into `.github/workflows/`.
- [ ] Replace every `__INFRA_SHA__` with the same full commit SHA of COPUR/EV_PNC_infra-modules.
- [ ] Select `profile: service`, `contracts` or `docs`. Set `contract-test-command` when the repository consumes or publishes shared contracts.
- [ ] Keep the existing audit and review workflows. Use the existing `CI_RUNNER` / `CI_RUNNER_LABELS` variables if needed; otherwise CI runs on free GitHub-hosted runners for public repositories.

```yaml
name: ci
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  context:
    uses: COPUR/EV_PNC_infra-modules/.github/workflows/reusable-context-ci.yml@__INFRA_SHA__
    with:
      profile: service
      tools-ref: __INFRA_SHA__
```

## Semantic version releases

- [ ] Add a root `VERSION` file, initially `0.1.0`, and a `CHANGELOG.md`. Keep the build version consistent with `VERSION`.
- [ ] Increase major versions for incompatible changes, minor versions for backward-compatible features and patch versions for backward-compatible fixes.
- [ ] Release by pushing a tag `v<VERSION>` on a tested commit from `main`. The release caller runs verification and then `reusable-context-release.yml`. Each repository versions itself independently.

## Personal-data schema convention

- [ ] Mark every field that identifies or can be linked to a person with the boolean `pii: true`, including OpenAPI, AsyncAPI, JSON Schema and Avro fields. Apply the annotation through referenced schemas as well.
- [ ] Use synthetic data only in examples and tests. Never commit secrets, certificates' private keys or personal data.

```yaml
type: object
properties:
  email:
    type: string
    pii: true
  chargingSessionStatus:
    type: string
```

```json
{"name": "vin", "type": "string", "pii": true}
```

## Final verification

- [ ] Run the build and tests locally, and run the standard checker from a COPUR/EV_PNC_infra-modules checkout:

```sh
go run ./cmd/pnc-context-check -root <repository-directory> -profile service
```

- [ ] Protect the main branch and require the repository's CI checks.
