#!/usr/bin/env bash
# Records the golden API contract from the Bun backend (../backend) into
# tests/feature/testdata/contract/. Run once while Bun still exists; go test
# replays the goldens against the Go app (tests/feature/contract_test.go) and
# never needs Bun.
#
# Bun runs in a pinned oven/bun container: ../backend is mounted read-only and
# copied (without node_modules/data) into the container, dependencies come
# from its bun.lock, and the database lives in a throwaway DATA_DIR.
set -euo pipefail

BUN_IMAGE="oven/bun:1.4.5"
here="$(cd "$(dirname "$0")" && pwd)"
app="$(cd "$here/.." && pwd)"
backend="$(cd "$app/../backend" && pwd)"
out="$app/tests/feature/testdata/contract"
mkdir -p "$out"

docker run --rm \
  -v "$backend:/backend:ro" \
  -v "$here/contract:/rec:ro" \
  -v "$out:/out" \
  --user "$(id -u):$(id -g)" \
  -e HOME=/tmp \
  "$BUN_IMAGE" sh -euc '
    mkdir -p /tmp/work /tmp/data
    cd /backend
    cp -R package.json bun.lock tsconfig.json src public /tmp/work/
    cd /tmp/work
    bun install --frozen-lockfile --production >/dev/null
    bun /rec/record.ts
  '
echo "goldens written to $out"
