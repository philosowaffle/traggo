#!/usr/bin/env bash
# Smoke-test that a traggo binary serves the real embedded web UI.
#
# Usage: .github/scripts/ui-smoke.sh <traggo-binary>
#
# Checks the page content, not the HTTP status or /healthz: both return 200
# when the binary was built without the `ui` tag and serves the placeholder.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: $0 <traggo-binary>" >&2
  exit 2
fi

binary="$1"
if [ ! -x "$binary" ]; then
  echo "::error::$binary is not an executable file" >&2
  exit 1
fi
binary="$(cd "$(dirname "$binary")" && pwd)/$(basename "$binary")"

PORT="${UI_SMOKE_PORT:-3132}"
workdir="$(mktemp -d)"
pid=""
cleanup() {
  if [ -n "$pid" ]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$workdir"
}
trap cleanup EXIT

# Run from a temp directory so the binary cannot pick up a stray .env or
# database from the repository checkout.
(
  cd "$workdir"
  exec env \
    TRAGGO_PORT="$PORT" \
    TRAGGO_LOG_LEVEL=error \
    TRAGGO_DATABASE_DIALECT=sqlite3 \
    TRAGGO_DATABASE_CONNECTION='file:ui-smoke?mode=memory&cache=shared' \
    "$binary"
) >"$workdir/server.log" 2>&1 &
pid=$!

ready=false
for _ in $(seq 1 30); do
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "::error::$binary exited before becoming ready" >&2
    cat "$workdir/server.log" >&2 || true
    exit 1
  fi
  if curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
    ready=true
    break
  fi
  sleep 1
done
if [ "$ready" != true ]; then
  echo "::error::$binary did not become ready on port $PORT within 30s" >&2
  cat "$workdir/server.log" >&2 || true
  exit 1
fi

html="$(curl -fsS "http://127.0.0.1:$PORT/")"

if grep -q 'Traggo UI is not embedded' <<<"$html"; then
  echo "::error::$binary serves the UI placeholder (built without -tags ui?)" >&2
  exit 1
fi
if ! grep -q 'id="root"' <<<"$html"; then
  echo "::error::$binary / does not contain id=\"root\"" >&2
  exit 1
fi
if ! grep -q '<title>Traggo</title>' <<<"$html"; then
  echo "::error::$binary / does not contain <title>Traggo</title>" >&2
  exit 1
fi

asset="$(grep -oE 'assets/index-[^"]*\.js' <<<"$html" | head -n1 || true)"
if [ -z "$asset" ]; then
  echo "::error::$binary / does not reference an assets/index-*.js bundle" >&2
  exit 1
fi
curl -fsS -o /dev/null "http://127.0.0.1:$PORT/$asset"

for path in manifest.json favicon-512x512.png maskable-icon-512x512.png apple-touch-icon.png; do
  curl -fsS -o /dev/null "http://127.0.0.1:$PORT/$path"
done

echo "UI smoke OK: $binary"
