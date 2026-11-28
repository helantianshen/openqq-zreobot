#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
tag=${1:?请传入镜像名和版本}
arch=${GOARCH:-$(go env GOHOSTARCH)}
unset BOT_ENV ONEBOT_WS_URL ONEBOT_TOKEN
while IFS= read -r line || [[ -n "$line" ]]; do
  line=${line%$'\r'}
  case "$line" in
    ''|'#'*) continue ;;
    BOT_ENV=*|ONEBOT_WS_URL=*|ONEBOT_TOKEN=*) export "$line" ;;
    *) echo "无法识别 config/.prod.env 配置项" >&2; exit 1 ;;
  esac
done < config/.prod.env
if [[ ${BOT_ENV:-} != production ]]; then
  echo "请在 config/.prod.env 中设置 BOT_ENV=production" >&2
  exit 1
fi
: "${ONEBOT_WS_URL:?请填写 config/.prod.env 中的 ONEBOT_WS_URL}"
: "${ONEBOT_TOKEN:?请填写 config/.prod.env 中的 ONEBOT_TOKEN}"

context=$(mktemp -d)
trap 'find "$context" -depth -delete' EXIT
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$context/bot" ./cmd/bot
cp Dockerfile "$context/"
cp /etc/ssl/certs/ca-certificates.crt "$context/"
docker build --platform "linux/$arch" --build-arg BOT_ENV --build-arg ONEBOT_WS_URL --build-arg ONEBOT_TOKEN -t "$tag" "$context"
