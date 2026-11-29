#!/usr/bin/env bash
# Run on the AETHER EC2 instance as root; no additional AWS resources.
set -euo pipefail
test "$(id -u)" = 0
: "${AETHER_PUBLIC_URL:?set current verified tunnel origin}"
[[ "$AETHER_PUBLIC_URL" =~ ^https://[a-z0-9-]+\.trycloudflare\.com$ ]]
# Native Kafka UI, restricted by the visitor proxy; private direct access via SSM.
if ! docker container inspect aether-kafka-ui >/dev/null 2>&1; then
 docker run -d --name aether-kafka-ui --restart unless-stopped --network aether-ec2_default -p 127.0.0.1:8093:8080 --memory 768m --cpus 0.75 --cap-drop ALL --security-opt no-new-privileges -e KAFKA_CLUSTERS_0_NAME=aether -e KAFKA_CLUSTERS_0_BOOTSTRAPSERVERS=kafka:29092 -e KAFKA_CLUSTERS_0_READONLY=true -e DYNAMIC_CONFIG_ENABLED=false -e SERVER_SERVLET_CONTEXT_PATH=/kafka -e JAVA_TOOL_OPTIONS='-Xms128m -Xmx384m' ghcr.io/kafbat/kafka-ui@sha256:c0585fdfed6a9b8adedc3b0965113d4a84f292d61e58a2c7dcc603394defb7d1
fi
# Keep the original Compose configuration and private network.
# The additional overlay configures real native base paths.
cat > /etc/aether/native-dashboards.yaml <<EOF
services:
  grafana:
    environment:
      GF_SERVER_ROOT_URL: "$AETHER_PUBLIC_URL/grafana/"
      GF_SERVER_SERVE_FROM_SUB_PATH: "false"
      GF_USERS_VIEWERS_CAN_EDIT: "false"
      GF_EXPLORE_ENABLED: "false"
  jaeger:
    environment:
      QUERY_BASE_PATH: /jaeger
EOF
cd /opt/aether/source
docker compose --project-name aether-ec2 --env-file /etc/aether/lab.env -f deploy/compose/events.yaml -f /etc/aether/ec2-overlay.yaml -f /etc/aether/native-dashboards.yaml --profile workflow --profile observability --profile cloud up -d --no-build --no-deps grafana jaeger
# Retain overlay across scheduled starts.
grep -q 'native-dashboards.yaml' /usr/local/sbin/aether-compose || sed -i 's@-f /etc/aether/ec2-overlay.yaml @-f /etc/aether/ec2-overlay.yaml -f /etc/aether/native-dashboards.yaml @' /usr/local/sbin/aether-compose
