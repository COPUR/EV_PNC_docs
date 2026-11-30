# EV_PNC_docs

Programme architecture, ADRs (`0001`–`0020`, `ADR-0012 rev 0.4`: Java 26 + Spring Boot 4.1.2, Go 1.27, Python, React Native — zero Kotlin; `ADR-0020` `P1-02`: Türkiye dual-region Managed Kubernetes `tr-istanbul-1` + `tr-ankara-1`), RFP v2.1, corridor-pilot specs, 22-topic Kafka event-backbone catalogue (`BACKWARD_TRANSITIVE` Avro schemas, `ADR-0010`), RFC 8594 API versioning & sunset policy, Wave 2 `X-12` commercial repositories (`EV_PNC_loyalty`, `EV_PNC_invoicing`, `EV_PNC_payments`, `EV_PNC_planner`), packaging checks, and PlantUML diagrams.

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
PYTHONDONTWRITEBYTECODE=1 python3 docs/architecture/kafka-backend/tools/eventflow_check.py docs/architecture/kafka-backend/tools/topics.csv --strict
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s docs/architecture/kafka-backend/tools -v
PYTHONDONTWRITEBYTECODE=1 python3 tools/packaging_check.py docs/architecture/kafka-backend/tools/components_v2_1.csv --strict
```

Apache-2.0.
