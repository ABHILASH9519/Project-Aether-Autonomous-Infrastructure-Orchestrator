# AETHER Command Center

The Go Command Center is a read-only view of the actual running standard-profile stack. It refreshes its fixed upstream health probes and aggregate Prometheus queries every 15 seconds. Missing or invalid data is displayed as unavailable, not zero. Service probes are reachability/readiness observations rather than end-to-end guarantees. It contains no operator tokens or arbitrary proxy functionality.

The EC2 lab uses a separate container on the existing Compose network, with host port 8090 bound to 127.0.0.1 only. Access using an authenticated SSM port-forwarding session, as documented in [EC2 deployment](ec2-budget.md). The service is not a public production portal. CI and EC2 runtime verification are separate; Kubernetes/GitOps and replicated failover profiles are not deployed by this budget profile.
