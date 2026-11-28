#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
tag=${1:?请传入镜像名和版本}
arch=${GOARCH:-$(go env GOHOSTARCH)}
context=$(mktemp -d)
trap 'find "$context" -depth -delete' EXIT
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$context/bot" ./cmd/bot
cp Dockerfile "$context/"
cp /etc/ssl/certs/ca-certificates.crt "$context/"
docker build --platform "linux/$arch" -t "$tag" "$context"
