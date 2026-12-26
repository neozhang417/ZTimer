#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
exec wrk -t50 -c200 -d30s --script=ztimer_create_timer.lua --latency \
  "http://127.0.0.1:${ZTIMER_HTTP_PORT:-19001}/ztimer/createTimer"
