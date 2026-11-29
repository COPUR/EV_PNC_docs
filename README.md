# EV_PNC_docs

Programme architecture, ADRs (`0001`–`0019`, `ADR-0012 rev 0.4`: Java 26 + Spring Boot 4, Go, Python, React Native — zero Kotlin), RFP v2.1, corridor-pilot specs, 22-topic Kafka event-backbone catalogue, packaging checks, and PlantUML diagrams.

## Verification
```bash
PYTHONDONTWRITEBYTECODE=1 python3 docs/architecture/kafka-backend/tools/eventflow_check.py docs/architecture/kafka-backend/tools/topics.csv --strict
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s docs/architecture/kafka-backend/tools -v
PYTHONDONTWRITEBYTECODE=1 python3 tools/packaging_check.py docs/architecture/kafka-backend/tools/components_v2_1.csv --strict
```

Apache-2.0.
