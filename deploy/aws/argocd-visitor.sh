#!/bin/bash
set -euo pipefail
: "${AETHER_PORTAL_REVISION:?exact portal revision required}"
: "${AETHER_PUBLIC_URL:?active tunnel origin required}"
export KUBECONFIG=/root/.kube/aether-ec2-gitops
kubectl -n argocd get application aether-control-api -o json | jq -e '.status.sync.status=="Synced" and .status.health.status=="Healthy"'
gateway=$(docker network inspect aether-ec2_default --format '{{(index .IPAM.Config 0).Gateway}}')
[[ "$gateway" =~ ^[0-9.]+$ ]]
sed -i "s/--address 127.0.0.1 svc/--address 127.0.0.1,$gateway svc/" /etc/systemd/system/aether-argocd-forward.service
systemctl daemon-reload
systemctl restart aether-argocd-forward.service
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
git -C /opt/aether/source archive "$AETHER_PORTAL_REVISION" services/command-center | tar -x -C "$dir"
tag="aether-command-center:${AETHER_PORTAL_REVISION:0:7}"
docker build -t "$tag" "$dir/services/command-center"
docker stop aether-command-center
docker rename aether-command-center aether-command-center-native-backup
if ! docker run -d --name aether-command-center --restart unless-stopped --network aether-ec2_default --add-host "aether-gitops-host:$gateway" --publish 127.0.0.1:8090:8090 --read-only --cap-drop ALL --security-opt no-new-privileges --memory 128m --cpus 0.5 "$tag"; then
 docker rename aether-command-center-native-backup aether-command-center
 docker start aether-command-center
 exit 1
fi
for i in $(seq 1 15); do
 if curl --max-time 4 -fsS "$AETHER_PUBLIC_URL/argocd/api/v1/applications" | jq -e 'any(.items[]?; .metadata.name=="aether-control-api" and .status.sync.status=="Synced" and .status.health.status=="Healthy")'; then
  curl --max-time 6 -fsS "$AETHER_PUBLIC_URL/argocd/" | grep -F '<base href="/argocd/">' >/dev/null
  curl --max-time 6 -fsS "$AETHER_PUBLIC_URL/argocd/api/v1/applications/aether-control-api/resource-tree" | jq -e 'any(.nodes[]?; .kind=="Deployment" and .name=="aether-control-api")'
  test "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$AETHER_PUBLIC_URL/argocd/api/v1/applications/aether-control-api/sync")" = 403
  echo VERIFIED_NATIVE_ARGOCD
  exit 0
 fi
 sleep 2
done
exit 1
