#!/usr/bin/env bash
# Checks that the image a packaged chart installs by default exists in the
# registry and, if a digest is given, is that image:
#
#   scripts/chart-image.sh dist/stellwerk-1.2.3.tgz [sha256:...]
set -euo pipefail

chart=$1 want=${2:-}
values=$(dirname "$0")/../test/chart/values.yaml
image=$(helm template stellwerk "$chart" -f "$values" | awk '$1 == "image:" { gsub(/"/, "", $2); print $2 }')
got=$(docker buildx imagetools inspect "$image" --format '{{.Manifest.Digest}}')
if [ -n "$want" ] && [ "$got" != "$want" ]; then
  echo "$image is $got, this release pushed $want" >&2
  exit 1
fi
echo "$image is $got"
