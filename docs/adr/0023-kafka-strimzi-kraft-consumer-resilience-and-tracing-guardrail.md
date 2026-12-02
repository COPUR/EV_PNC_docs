# ADR-0023: Kafka 4.3.2 KRaft, Strimzi 1.3.1, consumer resilience, and OpenTelemetry tracing guardrail

**Status:** accepted (2026-12-02) · **Date:** 2026-12-02

**Context.** (F) `ADR-0008`, `ADR-0009`, and `ADR-0011` establish Apache Kafka as the platform event backbone. (F) Production readiness requires hardened Strimzi KRaft broker/controller resource separation, ZooKeeper-free metadata quorum, strict Spring Boot 4.1.x consumer idempotency, controlled retry/DLT backoff that does not endlessly retry poison pills, and secured `kafka-ui` operational consoles.

**Decision.** Kafka cluster manifests and Spring Boot / Go consumers SHALL enforce the following hardening controls:
1. **Strimzi 1.3.1 + Apache Kafka 4.3.2 KRaft:** Separate `KafkaNodePool` CRDs for `controller` (3 nodes) and `broker` (3 nodes) in KRaft mode (no ZooKeeper), enforcing `min.insync.replicas >= 2` and replication factor `>= 3` on production topics, `unclean.leader.election.enable=false`, explicit `KafkaTopic` CRDs (`auto.create.topics.enable: false`), SCRAM-SHA-512 authentication + TLS listeners, and `PodDisruptionBudget` (`minAvailable: 2`).
2. **Spring Boot 4.1.x Consumer Resilience:**
   - Use `CooperativeStickyAssignor` (`partition.assignment.strategy`) and `AckMode.MANUAL_IMMEDIATE` (`enable-auto-commit: false`).
   - Enforce atomic database idempotency in the same `@Transactional` boundary as business writes (`INSERT INTO ... ON CONFLICT DO NOTHING` / unique key constraint on `event_id` or idempotency key) rather than non-atomic check-then-act reads.
   - Configure non-blocking `@RetryableTopic` (or `DefaultErrorHandler` + `DeadLetterPublishingRecoverer`) with exponential backoff + jitter (`jitter = 250`), `autoCreateTopics = "false"`, explicit poison-pill exception exclusion (`DeserializationException`, `IllegalArgumentException`, `MessageConversionException`) routed immediately to DLT, and durable `@DltHandler` persistence (`dlt_records`) with structured alert logging.
3. **End-to-End W3C Trace Continuity:** Enable `spring.kafka.template.observation-enabled: true` and `spring.kafka.listener.observation-enabled: true` (plus OTel header propagation in Go consumers) so `traceparent` continuity spans producer -> broker -> retry topics -> DLT -> database.
4. **Hardened `kafka-ui`:** Disable anonymous access; require RBAC (`OAuth2`/`OIDC` or scoped credentials), TLS ingress, masked sensitive topic headers/PII previews, and non-root container images free of unmitigated CRITICAL/KEV CVEs (`COPUR/cvedetector`).

**Options considered.**
- **Option A — Default auto-commit + unbounded `DefaultErrorHandler` + single combined KRaft node pool:** Rejected; causes duplicate processing on rebalance, consumer lag storms on poison pills, and noisy controller/broker contention.
- **Option B — Hardened Strimzi KRaft + atomic idempotent consumers + hardened `kafka-ui` (chosen):** Production-grade isolation, bounded retries, and full OTel observability.

**Consequences.**
- Topic CRDs must pre-provision main, `-retry-*`, and `-dlt` topics because `auto.create.topics.enable` is disabled.
- All Spring Boot Kafka services gain deterministic poison-pill handling and replayable DLT records.

**Open.** Audit existing Strimzi manifests across `EV_PNC_infra` and `EV_PnC_Consent_infra` during pre-prod readiness.

**Sources.** `docs/architecture/kafka-backend/adr/0008-kafka-event-backbone.md`, `0009-kafka-platform-and-hosting.md`, `0011-delivery-guarantees-and-sagas.md`, `COPUR/cvedetector`.
