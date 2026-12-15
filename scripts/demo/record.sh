#!/usr/bin/env bash
# record.sh: regenerate docs/assets/demo.gif and the screenshots of the README.
#
# Needs Docker and Go. It builds bfc for Linux from this checkout, builds the
# VHS image of scripts/demo/Dockerfile, and inside it runs setup.sh, which
# makes a fictional demo repository, then every scripts/demo/*.tape, which
# write into docs/assets. Run it from anywhere in the repository; it takes
# no arguments. See scripts/demo/README.md.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT

# Docker Desktop on Windows needs Windows paths, and Git Bash must not
# rewrite the container's paths.
host_path() { (cd "$1" && pwd -W 2>/dev/null) || (cd "$1" && pwd); }
export MSYS_NO_PATHCONV=1

arch=$(docker version --format '{{.Server.Arch}}')
echo "building bfc for linux/$arch"
(cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -o "$(host_path "$bin")/bfc" ./cmd/bfc)

echo "building the VHS image"
docker build -q -t bfc-demo-vhs "$(host_path "$root/scripts/demo")" >/dev/null

# On Linux the files written into docs/assets belong to the caller, not root.
user=()
if [ "$(uname -s)" = Linux ]; then
  user=(--user "$(id -u):$(id -g)")
fi

echo "recording"
docker run --rm "${user[@]}" \
  -v "$(host_path "$root"):/src" \
  -v "$(host_path "$bin"):/opt/bfc:ro" \
  -e PATH=/opt/bfc:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
  -e HOME=/tmp/demo/home \
  -w /src \
  --entrypoint bash \
  bfc-demo-vhs -c '
    set -e
    bash scripts/demo/setup.sh /tmp/demo
    cd /tmp/demo/shop
    for tape in /src/scripts/demo/*.tape; do
      echo "vhs $(basename "$tape")"
      vhs -q "$tape"
    done
  '

ls -l "$root"/docs/assets/demo.gif "$root"/docs/assets/screenshot-*.png
