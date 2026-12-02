# ADR-0022: Redis caching, Pub/Sub vs Streams, webhook durability, and distributed tracing guardrail

**Status:** accepted (2026-12-02) · **Date:** 2026-12-02

**Context.** (F) EV PnC and Consent workloads rely on Redis across session/charging-state caching, roaming webhook ingestion, consent gate checks, and edge notifications. (F) Unbounded fire-and-forget Redis Pub/Sub drops messages whenever a subscriber disconnects or restarts mid-flight, violating AWS Well-Architected Reliability Pillar controls (`REL04`, `REL05`, `REL06`, `REL09`, `REL11`). (F) Lost payment or roaming webhook packets and broken trace context across async boundaries impede incident forensics and replay.

**Decision.** All services using Redis SHALL obey a three-tier durability classification and mandatory tracing rules:
1. **Tier 1 (Money / Legal Consent / Billing State — Kafka + DB Outbox ONLY):** Payment capture/settlement, CDR billing/invoicing, and consent grant state mutations SHALL persist durably in transactional PostgreSQL outbox tables and publish to Apache Kafka (`ADR-0010`, `ADR-0011`). Redis Pub/Sub is STRICTLY BANNED for state or financial paths.
2. **Tier 2 (Operational Webhook / Retryable Work Queue — Redis Streams ONLY):** Operational webhook ingress (e.g., Stripe/provider webhooks) and background task queues MAY use Redis Streams (`XADD` with `MAXLEN ~`), MUST record the raw packet in persistent PostgreSQL before dispatch or side effects, MUST consume via Consumer Groups (`XREADGROUP`) with explicit `XACK`, and MUST run `XPENDING` + `XAUTOCLAIM` recovery with bounded retries (`maxDeliveries`) -> dead-letter stream + idempotent processing table (`event_id` deduplication).
3. **Tier 3 (Ephemeral Fan-Out / Live UI Push — Redis Pub/Sub ONLY):** Ephemeral live dashboard/telemetry fan-out where message loss on disconnect is benign.
4. **End-to-End W3C Tracing (`traceparent`):** Producers SHALL inject OpenTelemetry W3C `traceparent` (plus `tracestate` when present) into stream entry fields (`traceparent`) and extract parent span context on consumer execution so async webhook/worker hops appear under one distributed trace.
5. **Failure Semantics:** Non-authoritative read caches fail open with DB fallback; the Consent PEP (`TR-05`) and idempotency/fencing guards fail closed (`503`/deny) when truth stores are unreachable.

**Options considered.**
- **Option A — Allow Redis Pub/Sub for webhook/event hand-off:** Rejected; causes silent packet loss on pod eviction or restart.
- **Option B — 3-tier classification with Streams PEL recovery + W3C tracing (chosen):** Matches `REL04/05/06/09/11` and guarantees at-least-once recoverable delivery with deduplication.

**Consequences.**
- Webhook consumers need explicit idempotency storage and `XAUTOCLAIM` background sweeper configuration.
- Uniform observability across HTTP ingress -> Redis Stream -> worker/DB spans.

**Open.** Service owners verify Stripe/provider webhook handlers comply during Wave 2/3 audits.

**Sources.** `docs/architecture/kafka-backend/adr/0011-delivery-guarantees-and-sagas.md`, AWS Well-Architected Reliability Pillar (`REL04`, `REL05`, `REL06`, `REL09`, `REL11`).
