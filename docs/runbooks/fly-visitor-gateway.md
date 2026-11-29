# Fly.io visitor gateway

Deploy the repository root, branch main. Root Dockerfile builds the Go Command Center in gateway mode; fly.toml listens on port 8090 with HTTPS, shared-cpu-1x, 256 MB, autostop/autostart and zero minimum Machines. The default region is arn, near the Stockholm EC2 instance. Existing EC2/local Dockerfile retains native mode.

This is a public gateway, not a second deployment of Kafka, PostgreSQL, Kubernetes, Argo CD, Grafana or Jaeger. It never contacts private Docker DNS from Fly. Without an origin, the landing page explicitly reports backend unavailable; healthz checks gateway liveness, not backend health. Native routes and status data only come from the actual EC2 visitor gateway. No fake data.

## Deploy

In the Fly GitHub importer select the repository root and main; the Dockerfile and fly.toml are already committed. Do not let an importer create a branch with generated files. CLI alternative from repository root, with Fly CLI authenticated:

```sh
fly launch --no-deploy --copy-config
fly deploy --ha=false
fly scale count 1
fly status
```

If the app already exists, use fly deploy instead of launch. Use your assigned app name if the proposed name is unavailable. Check the actual plan and charges; Fly compute, builds, storage and bandwidth may be billed independently of AWS. No dedicated IP, volume or database is needed for this gateway. Review and stop unwanted Machines if the importer creates more than one.

## Connect the real backend

Once a **stable HTTPS origin** has been established for the EC2 read-only visitor gateway:

```sh
fly secrets set AETHER_BACKEND_ORIGIN=https://your-stable-backend-origin
fly status
```

The placeholder must be replaced. Do not use the expired Quick Tunnel URL. The origin must be an HTTPS scheme/host with no path or credentials, and must not point to this Fly app itself. Keep EC2 management APIs private. Configure Grafana's root URL to the public Fly hostname plus /grafana/; apply the native dashboard overlay and latest Argo CD browser fix on EC2. Existing temporary tunnel provisioning is not an automatic durable origin solution. A named tunnel with an owned hostname or another secured persistent connection is still required. The Fly gateway will show an offline page when the backend is unavailable, including scheduled EC2 stops.

Verify the assigned Fly URL: GET /, /api/v1/status, /grafana/d/aether-http/aether-http-operations, /kafka/, /jaeger/, /argocd/. Check actual browser assets and live queries; mutation requests and raw Kafka message browsing must be rejected. Do not claim a fully live public portal until those checks pass. EC2's existing 09:00–15:00 Asia/Kolkata schedule remains unchanged.

## GitHub Actions deployment fallback
The Fly visitor gateway deployment workflow builds and checks the root Dockerfile even without a Fly credential. For actual deployment, create an app-scoped deploy token for the existing application and save it as the GitHub Actions repository secret FLY_API_TOKEN. Never paste the token into chat or commit it. Run the workflow from main. It checks the existing app, builds locally on the runner, uses --ha=false, verifies the public gateway, and reports the real backend status separately. It does not create databases, apps or a redundant HA pair; existing machine counts are not automatically reduced. Automatic deployment is deliberately limited to changes to the workflow itself; later source updates are deployed through manual dispatch to avoid unintended charges. The present Fly MCP grant covers PostgreSQL and organization access only, so cannot directly deploy Machines. See https://fly.io/docs/launch/continuous-deployment-with-github-actions/.
