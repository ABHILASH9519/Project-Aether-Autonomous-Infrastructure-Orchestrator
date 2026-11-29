# Local release acceptance checklist

Before marking a versioned local release ready, run the Release candidate validation workflow on main. Changes to the gate workflow or its script also start validation automatically. It dispatches the nine required checks at the exact current SHA and rejects missing, skipped, cancelled, failed or stale-revision runs. The workflow publishes a JSON report and run links. It never creates a release tag or publishes a container to an external registry.

Required checks: Control API; event fabric (Go race/vet/build, replay, approval, CLI, archive recovery, backup/restore, telemetry and measured load); configuration management; Kubernetes (storage, isolation and worker replacement); Argo CD (digest pull, sync and drift correction); supply chain (zero reported HIGH/CRITICAL application-image findings); fixture mTLS; Kafka broker failover; PostgreSQL primary failover.

The workflow requires Actions write permission to dispatch the checks with its repository token. Run it only on an isolated candidate on main and avoid commits until it finishes; otherwise the branch-head guard fails and the candidate must be revalidated. A green report is a necessary release criterion, not proof of production readiness. Review README, SECURITY.md and the scope/limitations before creating a release. No release has been tagged by this workflow.

## Accepted candidate

[Local v1.0](releases/local-v1.0.md) passed all nine checks at `f97de78530825b95724322547a875e362d282aa9` in [run 46157173892](https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator/actions/runs/46157173892). Scope review is recorded in the acceptance document. Formal release publication is handled separately by the [release packaging workflow](../../.github/workflows/publish-local-release.yml), which rechecks the accepted revision, packages source and CLI assets, and publishes only after checksums pass.

## Published release

[GitHub Release v1.0.0](https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator/releases/tag/v1.0.0) was successfully published by [run 46266237942](https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator/actions/runs/46266237942). The tag targets f97de78530825b95724322547a875e362d282aa9. The release includes source, five CLI platform packages, SHA256SUMS and CI evidence.
