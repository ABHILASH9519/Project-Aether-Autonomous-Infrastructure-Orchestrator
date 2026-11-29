#!/usr/bin/env bash
# Package only the verified v1.0 source, never the untested current branch.
set -euo pipefail
: "${GITHUB_REPOSITORY:?}" "${GITHUB_OUTPUT:?}" "${RUNNER_TEMP:?}"
evidence=docs/releases/local-v1.0-evidence.json
revision=$(jq -er '.revision' "$evidence")
test "$revision" = f97de78530825b95724322547a875e362d282aa9
git merge-base --is-ancestor "$revision" HEAD
jq -e '.branch=="main" and .validation.conclusion=="success" and (.runs|length)==9 and ([.runs[].id]|unique|length)==9' "$evidence" >/dev/null
verify_run(){
 local id="$1" name="$2" event="$3"
 gh api "repos/$GITHUB_REPOSITORY/actions/runs/$id" | jq -e --arg rev "$revision" --arg name "$name" --arg event "$event" '.head_sha==$rev and .head_branch=="main" and .name==$name and .event==$event and .status=="completed" and .conclusion=="success"' >/dev/null
}
verify_run "$(jq -er .validation.id "$evidence")" "Release candidate validation" push
for name in "Control API" "Event fabric" "Configuration management" "Kubernetes lab" "Argo CD GitOps lab" "Supply chain evidence" "Fixture mutual TLS" "Kafka broker failover" "PostgreSQL primary failover"; do
 id=$(jq -er --arg name "$name" '[.runs[]|select(.workflow==$name)] | if length==1 then .[0].id else error("missing or duplicate workflow") end' "$evidence")
 verify_run "$id" "$name" workflow_dispatch
done
out="$RUNNER_TEMP/aether-release"
src="$RUNNER_TEMP/aether-verified-source"
mkdir -p "$out"
git worktree add --detach "$src" "$revision"
trap 'git worktree remove --force "$src"' EXIT
git archive --format=tar.gz --prefix=aether-1.0.0/ "$revision" > "$out/aether-1.0.0-source.tar.gz"
cp "$evidence" "$out/local-v1.0-evidence.json"
cp docs/releases/local-v1.0.md "$out/ACCEPTANCE.md"
cp docs/releases/RELEASE_NOTES.md "$out/RELEASE_NOTES.md"
for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
 os=${platform%/*}; arch=${platform#*/}
 name="aether-1.0.0-cli-$os-$arch"
 dir="$RUNNER_TEMP/$name"
 mkdir -p "$dir"
 suffix=""
 [[ "$os" != windows ]] || suffix=.exe
 (
   cd "$src/services/event-fabric"
   for cmd in aetherctl loadtest; do
     CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -mod=readonly -trimpath -o "$dir/$cmd$suffix" "./cmd/$cmd"
     go version -m "$dir/$cmd$suffix"
   done
 )
 cp "$src/LICENSE" "$dir/LICENSE"
 cp "$src/docs/runbooks/operator-demo.md" "$dir/OPERATOR_DEMO.md"
 if [[ "$os" == windows ]]; then
   (cd "$RUNNER_TEMP" && zip -q -r "$out/$name.zip" "$name")
 else
   tar -C "$RUNNER_TEMP" -czf "$out/$name.tar.gz" "$name"
 fi
done
# Executable usage smoke on the native runner. aetherctl requires explicit approval.
native="$RUNNER_TEMP/aether-1.0.0-cli-linux-amd64/aetherctl"
rc=0
"$native" > "$RUNNER_TEMP/aether-cli-usage.txt" 2>&1 || rc=$?
test "$rc" = 2
grep -F 'usage: aetherctl demo -approve-lab' "$RUNNER_TEMP/aether-cli-usage.txt"
(cd "$out" && sha256sum * > SHA256SUMS && sha256sum --check SHA256SUMS)
echo "revision=$revision" >> "$GITHUB_OUTPUT"
