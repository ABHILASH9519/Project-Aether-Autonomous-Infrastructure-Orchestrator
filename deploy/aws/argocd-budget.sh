#!/bin/bash
# Install a real single-node Kubernetes GitOps control plane on the same EC2.
# This manages the actual AETHER control API; Compose retains the event stack.
set -euo pipefail
: "${AETHER_GITOPS_REVISION:?exact manifest revision required}"
[[ "$AETHER_GITOPS_REVISION" =~ ^[a-f0-9]{40}$ ]]
test "$(id -u)" = 0
# Refuse if insufficient free space or memory to avoid destabilizing the live stack.
awk '/MemAvailable:/{exit !($2>=3500000)}' /proc/meminfo
test "$(df -Pm / | awk 'NR==2{print $4}')" -ge 10000
install -d -m 0700 /root/.kube
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
curl --proto '=https' -fsSLO https://kind.sigs.k8s.io/dl/v0.30.0/kind-linux-amd64
curl --proto '=https' -fsSLO https://kind.sigs.k8s.io/dl/v0.30.0/kind-linux-amd64.sha256sum
sha256sum -c kind-linux-amd64.sha256sum
install -m 0755 kind-linux-amd64 /usr/local/bin/kind
curl --proto '=https' -fsSLO https://dl.k8s.io/release/v1.34.0/bin/linux/amd64/kubectl
curl --proto '=https' -fsSLO https://dl.k8s.io/release/v1.34.0/bin/linux/amd64/kubectl.sha256
echo "$(cat kubectl.sha256)  kubectl" | sha256sum -c -
install -m 0755 kubectl /usr/local/bin/kubectl
export KUBECONFIG=/root/.kube/aether-ec2-gitops
if ! kind get clusters | grep -Fxq aether-gitops; then
 kind create cluster --name aether-gitops --image kindest/node:v1.34.0@sha256:7416a61b42b1662ca6ca89f02028ac133a309a2a30ba309614e8ec94d976dc5a --wait 180s
fi
kind export kubeconfig --name aether-gitops --kubeconfig "$KUBECONFIG"
cd /opt/aether/source
docker build -t aether-control-api:ec2-v1 services/control-api
kind load docker-image aether-control-api:ec2-v1 --name aether-gitops
kubectl create namespace argocd --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -n argocd --server-side --force-conflicts -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.3/manifests/install.yaml
kubectl wait --for=condition=Established crd/applications.argoproj.io crd/appprojects.argoproj.io --timeout=120s
kubectl create namespace aether --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f deploy/gitops/project.yaml
# Native UI read-only visitor role scoped to this one real application.
kubectl -n argocd patch cm argocd-cm --type merge -p '{"data":{"users.anonymous.enabled":"true"}}'
kubectl -n argocd patch cm argocd-rbac-cm --type merge -p '{"data":{"policy.default":"role:aether-visitor","policy.csv":"p, role:aether-visitor, applications, get, aether-lab/aether-control-api, allow\np, role:aether-visitor, projects, get, aether-lab, allow"}}'
kubectl -n argocd patch cm argocd-cmd-params-cm --type merge -p '{"data":{"server.insecure":"true","server.rootpath":"/argocd","server.basehref":"/argocd"}}'
kubectl -n argocd rollout restart deployment/argocd-server
cat <<EOF | kubectl apply -f -
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: aether-control-api
  namespace: argocd
spec:
  project: aether-lab
  source:
    repoURL: https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator.git
    targetRevision: $AETHER_GITOPS_REVISION
    path: deploy/gitops/ec2-control
  destination:
    server: https://kubernetes.default.svc
    namespace: aether
  syncPolicy:
    automated:
      prune: false
      selfHeal: true
EOF
kubectl -n argocd rollout status deployment/argocd-server --timeout=300s
kubectl -n argocd rollout status deployment/argocd-repo-server --timeout=300s
for i in $(seq 1 90); do
 if kubectl -n argocd get application aether-control-api -o json | jq -e '.status.sync.status=="Synced" and .status.health.status=="Healthy"' >/dev/null; then break; fi
 sleep 3
done
kubectl -n argocd get application aether-control-api -o json | jq -e '{sync:.status.sync.status,health:.status.health.status,revision:.status.sync.revision}|select(.sync=="Synced" and .health=="Healthy")'
kubectl -n aether rollout status deployment/aether-control-api --timeout=120s
cat > /etc/systemd/system/aether-argocd-forward.service <<'UNIT'
[Unit]
Description=AETHER private native Argo CD port forward
After=docker.service
Requires=docker.service
[Service]
Environment=KUBECONFIG=/root/.kube/aether-ec2-gitops
ExecStart=/usr/local/bin/kubectl -n argocd port-forward --address 127.0.0.1 svc/argocd-server 8094:80
Restart=always
RestartSec=10
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable --now aether-argocd-forward.service
for i in $(seq 1 20); do
 if curl -fsS --max-time 4 http://127.0.0.1:8094/argocd/api/v1/applications | jq -e 'any(.items[]?; .metadata.name=="aether-control-api" and .status.sync.status=="Synced" and .status.health.status=="Healthy")'; then exit 0; fi
 sleep 2
done
exit 1
