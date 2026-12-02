# EV_PNC_docs

Programme architecture, ADRs (`0001`–`0023`, `ADR-0012 rev 0.5` & `ADR-0021`: Zero-Python enterprise stack — Java 26 + Spring Boot 4.1.2, Go 1.27, React Native; zero Python, zero Kotlin; `ADR-0020` `P1-02`: Türkiye dual-region Managed Kubernetes `tr-istanbul-1` + `tr-ankara-1`; `ADR-0022`: Redis Streams/tracing; `ADR-0023`: Kafka KRaft/Strimzi/consumer resilience), RFP v2.1, corridor-pilot specs, 22-topic Kafka event-backbone catalogue (`BACKWARD_TRANSITIVE` Avro schemas, `ADR-0010`), RFC 8594 API versioning & sunset policy, Wave 2 `X-12` commercial repositories (`EV_PNC_loyalty`, `EV_PNC_invoicing`, `EV_PNC_payments`, `EV_PNC_planner`), Go 1.27 packaging/eventflow validators, and PlantUML diagrams.

## Architecture Diagrams

### 9-Pillar Synchronous & Asynchronous Blueprint

![9-Pillar Sync & Async Blueprint](docs/architecture/diagrams/nine-pillar-sync-async-blueprint.svg)

Source: [nine-pillar-sync-async-blueprint.puml](docs/architecture/diagrams/nine-pillar-sync-async-blueprint.puml) · Policy: [API Versioning & Sunset Policy (RFC 8594)](docs/architecture/api-versioning-and-sunset-policy.md)

### EV_PNC Platform & Consent Ecosystem — C4 Landscape

![EV_PNC Platform & Consent Ecosystem C4 Landscape](docs/architecture/diagrams/platform-c4-landscape.svg)

Source: [platform-c4-landscape.puml](docs/architecture/diagrams/platform-c4-landscape.puml)

### PnC Real-Time Authorize with Fail-Closed Consent Gate

![PnC Real-Time Authorize Sequence](docs/architecture/diagrams/pnc-roaming-authorize-sequence.svg)

Source: [pnc-roaming-authorize-sequence.puml](docs/architecture/diagrams/pnc-roaming-authorize-sequence.puml)

## Verification
```bash
(cd tools && go vet ./... && go test -race -v ./...)
(cd tools && go run ./cmd/eventflow-check ../docs/architecture/kafka-backend/tools/topics.csv --strict)
(cd tools && go run ./cmd/packaging-check ../docs/architecture/kafka-backend/tools/components_v2_1.csv --strict)
```

Apache-2.0.
