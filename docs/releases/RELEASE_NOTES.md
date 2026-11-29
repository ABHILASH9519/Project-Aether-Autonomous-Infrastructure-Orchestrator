# AETHER v1.0.0 — verified local release

AETHER is a local-first, event-driven infrastructure orchestration platform built in Go. Its first accepted release transforms synthetic alerts into durable, explicitly approved and independently verified repair workflows.

## Features
- Kafka event processing with durable PostgreSQL inbox/outbox, optimistic incident transitions and Redis admission control.
- OPA authorization, separate operator and approver credentials, verified Go and Ansible/Puppet fixture adapters, durable audit and automatic LocalStack S3 archive recovery.
- Docker Compose, Kubernetes/Helm, Argo CD digest-pinned GitOps, Prometheus/Grafana and OpenTelemetry/Jaeger.
- Optional fixture mutual TLS, application worker recovery, separate three-broker Kafka and three-instance PostgreSQL failover profiles.
- Measured load-test evidence, backup/restore drills, dependency checksums, SBOM and application-image vulnerability gate.

## Verification
All nine mandatory workflows passed at source revision [f97de78](https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator/commit/f97de78530825b95724322547a875e362d282aa9). [Exact-revision release validation](https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator/actions/runs/46157173892) is the acceptance evidence. The release tag points to that tested revision, not a later documentation or packaging commit.

Download the source archive and follow its local runbook. Optional CLI packages include aetherctl and loadtest for Linux, macOS and Windows (amd64; Linux/macOS also arm64). The CLI requires the separately running local stack and explicit lab approval. Verify assets with SHA256SUMS. Cross-platform CLI binaries are compiled, not runtime tested on every operating system.

## Scope
This is a fully functional local engineering release, not production infrastructure automation. The repair targets are synthetic and allowlisted; no arbitrary host commands, cloud credentials or paid services are required. HA profiles are separately tested on a single host, and the application-image security gate does not cover all infrastructure images. See the accompanying acceptance record and machine-readable CI evidence for details.
