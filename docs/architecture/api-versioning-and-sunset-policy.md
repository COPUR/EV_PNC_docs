# API Versioning, Deprecation & Sunset Policy (RFC 8594)

1. **URI Major Versioning:** All public REST endpoints carry an explicit major version prefix (`/v1/`, `/v2/`). Additive optional fields never bump the major version.
2. **Deprecation & Sunset Headers (RFC 8594):** Any deprecated route MUST emit:
   - `Deprecation: true`
   - `Sunset: <HTTP-date>` (minimum 180-day migration window for external partners)
   - `Link: <migration-guide-or-openapi>; rel="sunset"`
3. **Async Event Dual-Schema Window:** Breaking Kafka payload changes publish a new `.v2` topic while keeping `.v1` active until all registered consumer groups migrate (`ADR-0010`, `BACKWARD_TRANSITIVE`).
4. **Error Contract (RFC 9457):** Non-2xx responses return `application/problem+json` (`type`, `title`, `status`, `detail`) with `X-Request-ID` and `traceparent` — never stack traces.
