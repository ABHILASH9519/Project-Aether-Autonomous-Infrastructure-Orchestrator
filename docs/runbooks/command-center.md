# AETHER Command Center

The Go Command Center is a read-only view of the actual running standard-profile stack. It refreshes its fixed upstream health probes and aggregate Prometheus queries every 15 seconds. Missing or invalid data is displayed as unavailable, not zero. Service probes are reachability/readiness observations rather than end-to-end guarantees. It contains no operator tokens or arbitrary proxy functionality.

The EC2 lab uses a separate container on the existing Compose network, with host port 8090 bound to 127.0.0.1 only. Access using an authenticated SSM port-forwarding session, as documented in [EC2 deployment](ec2-budget.md). The service is not a public production portal. CI and EC2 runtime verification are separate; Kubernetes/GitOps and replicated failover profiles are not deployed by this budget profile.

## Optional temporary public HTTPS access
A separate, optional CloudFormation stack grants only outbound TCP 7844 to Cloudflare Tunnel regions. No EC2 ingress is opened. The temporary-public-view.sh script installs cloudflared using the official signed APT repository and launches a nonpersistent, unprivileged systemd tunnel targeting only port 8090. It checks the actual public status response and rejects mutation/incident endpoints before printing the URL. The temporary tunnel expires within 30 minutes or when EC2 stops, and is not restarted automatically. It is not a stable production URL or an SLA-backed deployment; use a named tunnel with an owned domain for that. The AWS security group egress rules are managed by the separate stack and can be removed by deleting that stack. The read-only page exposes aggregate observations only, not credentials, incident details or management tools. Source: https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/ and https://developers.cloudflare.com/tunnel/configuration/.

## Native views
The EC2 native-dashboard overlay adds Kafbat Kafka UI v1.5.1 (digest pinned), Grafana subpath and Jaeger base path. The Go visitor gateway permits only fixed upstreams and selected read endpoints, denies Kafka message browsing and writes, restricts Grafana query bodies, and bounds concurrent requests. Native admin controls remain private. Argo CD is a separate Kubernetes deployment and must not be shown as running until independently verified. Temporary URL remains dependent on the tunnel and EC2 schedule. CI and browser/API verification required.

## Fly.io public gateway
See [Fly visitor gateway](fly-visitor-gateway.md). The root Dockerfile and fly.toml deploy only the lightweight public gateway. Native dashboards require a stable EC2 visitor origin; an unavailable backend is reported honestly.
