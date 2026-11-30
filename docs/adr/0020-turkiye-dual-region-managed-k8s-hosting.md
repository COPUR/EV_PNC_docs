# ADR-0020: Adopt Türkiye dual-region Managed Kubernetes (`tr-istanbul-1` + `tr-ankara-1`) for `P1-02`

**Status:** accepted · **Date:** 2026-11-30 · **Resolves:** `P1-02` · **Complements:** [ADR-0009](../architecture/kafka-backend/adr/0009-kafka-platform-and-hosting.md)

**Context.**
- **F (`RC-NFR-002`, KVKK Law No. 6698):** All Roaming Consent Registry grants, decision logs, revocations, backups, and payment/invoicing personal data must reside within the Republic of Türkiye unless a verified KVKK Art. 9 cross-border safeguard (`RC-SFG-001..003`) applies to a minimal roaming payload.
- **F (`ADR-0009`):** Apache Kafka 4.x runs in KRaft mode via the Strimzi operator (`replication.factor=3`, `min.insync.replicas=2`, `acks=all`) so the platform remains cloud-agnostic and portable across Kubernetes providers.
- **F (`EV_PnC_Consent_infra`, `EV_PNC_infra`):** Disaster-recovery targets require `RPO <= 5 min` and `RTO <= 1 h` across two geographically distinct Türkiye availability zones/regions, 400-day `COMPLIANCE` WORM object lock for signed consent receipts (`ADR-0003`), static outbound NAT egress allocation references for roaming hub allow-listing (`TR-17`), and isolated KMS/HSM partitions per hub (`TR-18`).

**Decision.**
Adopt a **Türkiye Dual-Region Managed Kubernetes** hosting baseline (`tr-istanbul-1` primary active region + `tr-ankara-1` warm standby region) using upstream CNCF/cloud-portable primitives:
1. **Compute & Orchestration:** Managed Kubernetes (`1.31+`) in `tr-istanbul-1` (active) and `tr-ankara-1` (warm standby) managed declaratively via ArgoCD (`EV_PNC_infra/argocd/platform-applicationset.yaml`) and the shared Helm library chart (`EV_PNC_infra-modules/helm/library/ev-pnc-common`).
2. **Event Backbone (`ADR-0009`):** Strimzi-operated Apache Kafka 4.x (KRaft, 3 dedicated controllers + 3 brokers in primary) with MirrorMaker 2 offset-synced replication to `tr-ankara-1` and Apicurio Schema Registry (`BACKWARD_TRANSITIVE`).
3. **Stateful Persistence & WORM Evidence:** Primary PostgreSQL 17 in `tr-istanbul-1` with synchronous local HA + streaming standby in `tr-ankara-1` (`RPO <= 5 min`, `RTO <= 1 h`), backed by Türkiye-resident S3-compatible Object Lock (`COMPLIANCE`, `400` days) for `RC-AUD-*` signed receipts.
4. **Network & Cryptographic Isolation (`TR-17`, `TR-18`):** Dedicated per-environment static NAT egress allocation IDs injected via secret/parameter store references (never hardcoded public IP literals in git) and separate KMS/HSM partitions (`hubject-qa`, `hubject-prod`, `gireve`, `echx`, `consent-worm-signing`).

**Options considered.**
- **Option 1 — Türkiye Dual-Region Managed Kubernetes (`tr-istanbul-1` + `tr-ankara-1`, Kubernetes/Strimzi portable) [Selected]:** Satisfies `RC-NFR-002` Türkiye residency and `RPO <= 5 min` / `RTO <= 1 h` without hyperscaler lock-in, keeping all 6 Terraform modules in `EV_PNC_infra-modules` provider-portable.
- **Option 2 — Hyperscaler Outposts / Dedicated Local Region Only:** Higher fixed hardware commitment before the 2026-12-07 corridor pilot Go/No-Go gate.
- **Option 3 — Sovereign On-Prem Tier-III/IV Bare-Metal OpenShift/RKE2:** Longest procurement lead time and highest day-2 hardware operations burden during Wave 2–3 rollout.

**Consequences.**
- **Easier:** Immediate alignment between `EV_PNC_infra-modules`, `EV_PNC_infra`, and `EV_PnC_Consent_infra`; zero vendor-proprietary broker/runtime APIs in Java 26 or Go 1.27 services; straightforward provider binding in `envs/{dev,test,preprod,prod}`.
- **Harder:** Platform SRE owns Strimzi Kafka 4.x KRaft upgrades, MirrorMaker 2 lag monitoring, and quarterly `tr-istanbul-1 -> tr-ankara-1` failover drills.

**Open.**
- Bind concrete provider account/VPC/EIP resource IDs inside private secret stores during live cluster provisioning and submit allocated QA/PROD NAT egress IPs to the Hubject portal (`TR-17`).

**Sources.**
- [ADR-0009: Kafka platform and hosting](../architecture/kafka-backend/adr/0009-kafka-platform-and-hosting.md)
- `COPUR/EV_PNC_infra-modules` (`terraform/modules/*`, `helm/library/ev-pnc-common`)
- `COPUR/EV_PNC_infra` (`envs/{dev,test,preprod,prod}`)
- `COPUR/EV_PnC_Consent_infra` (`runbooks/dr-failover-turkiye-dual-dc.md`)
