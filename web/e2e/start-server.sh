#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
bin=$(mktemp)
data=$(mktemp -d)

cleanup() {
  rm -rf "$bin" "$data"
}
trap cleanup EXIT INT TERM

cd "$root"
go build -o "$bin" ./cmd/flaguinho

cd "$data"
export PORT="${PORT:-3016}"
export SECRET_KEY="${SECRET_KEY:-secret}"
export SERVICE_CLIENT_AT="${SERVICE_CLIENT_AT:-service}"
export SDK_CLIENT_AT="${SDK_CLIENT_AT:-sdk}"
export REPOSITORY_TYPE=jsonfile
export ADMIN_USERS='admin@example.com:$2a$10$6/oR1gXPk4QWpxNUcyTfz.fguFrPR.vplqcNERFZz0N2p1/iFFrZO'

"$bin"
