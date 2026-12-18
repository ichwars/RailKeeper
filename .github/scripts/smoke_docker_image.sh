#!/usr/bin/env bash
set -euo pipefail

image="${1:?Usage: smoke_docker_image.sh IMAGE ARCH}"
expected_arch="${2:?Usage: smoke_docker_image.sh IMAGE ARCH}"
actual_arch="$(docker image inspect "$image" --format '{{.Architecture}}')"
if [[ "$actual_arch" != "$expected_arch" ]]; then
  echo "Expected $expected_arch image, got $actual_arch" >&2
  exit 1
fi

container=''
cleanup() {
  result=$?
  if [[ -n "$container" ]]; then
    if [[ "$result" != 0 ]]; then
      docker logs "$container" >&2 || true
    fi
    docker rm --force --volumes "$container" >/dev/null
  fi
  exit "$result"
}
trap cleanup EXIT

# An anonymous /data volume exercises first-run SQLite migration and seed loading.
container="$(docker run --detach --publish 127.0.0.1::8080 --read-only \
  --cap-drop ALL --security-opt no-new-privileges:true --tmpfs /tmp "$image")"

ready=false
for ((attempt = 0; attempt < 60; attempt++)); do
  if docker exec "$container" railkeeper healthcheck; then
    ready=true
    break
  fi
  if [[ "$(docker inspect "$container" --format '{{.State.Running}}')" != true ]]; then
    echo 'Container stopped before becoming ready' >&2
    exit 1
  fi
  sleep 1
done
if [[ "$ready" != true ]]; then
  echo 'Container did not become ready within 60 seconds' >&2
  exit 1
fi

identity="$(docker exec "$container" railkeeper version)"
expected_go="go$(tr -d '\r\n' < .go-version)"
jq -e --arg platform "linux/$expected_arch" --arg compiler "$expected_go" --arg commit "${GITHUB_SHA:-}" '
  .build.platform == $platform and .build.goVersion == $compiler and
  ($commit == "" or (.build.commit == $commit and (.build.status == "release" or .build.status == "development")))
' <<< "$identity"
mkdir -p output
image_id="$(docker image inspect "$image" --format '{{.Id}}')"
jq --arg imageID "$image_id" '. + {imageID: $imageID}' <<< "$identity" > "output/docker-qualification-$expected_arch.json"

host_port="$(docker port "$container" 8080/tcp)"
curl --fail --silent --show-error --noproxy '*' "http://$host_port/api/v1/setup/status" |
  jq -e '.setupRequired == true'
curl --fail --silent --show-error --noproxy '*' "http://$host_port/" |
  grep -q '<div id="root"></div>'
setup_code="$(docker cp "$container:/data/setup-code.txt" - | tar -xOf -)"
if [[ ! "$setup_code" =~ ^[A-Za-z0-9_-]{43}$ ]]; then
  echo 'Could not read the initial setup code from the data volume' >&2
  exit 1
fi
echo "Docker smoke test passed for linux/$expected_arch"
