#!/usr/bin/env bash
# Regenerates the documentation screenshots in docs/images/ (needs Docker only).
# Builds the frontend, serves it with a fake backend and captures it with Playwright.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
docker run --rm \
    -v "$ROOT/gui/frontend:/src/frontend:ro" \
    -v "$ROOT/scripts/screenshots:/shots:ro" \
    -v "$ROOT/docs/images:/out" \
    mcr.microsoft.com/playwright:v1.49.1-noble \
    bash -c '
        set -e
        cp -r /src/frontend /work && cd /work
        npm ci --silent && npx vite build --logLevel warn
        (npx vite preview --port 4173 --strictPort >/dev/null 2>&1 &)
        mkdir -p /cap && cp /shots/*.mjs /shots/*.js /cap/ && cd /cap
        npm init -y >/dev/null && npm i --silent playwright@1.49.1
        sleep 2
        node capture.mjs
        chown -R '"$(id -u):$(id -g)"' /out
    '
