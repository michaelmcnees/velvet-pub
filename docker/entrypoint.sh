#!/bin/sh
set -e

# Uploads are buffered here before they move into a library, so large videos land on the data volume.
mkdir -p "${TMPDIR:-/tmp}"

case "$1" in
  serve)
    if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
      /app/app migrate --force
    fi
    exec /app/app
    ;;
  worker)
    exec /app/app queue:work --concurrency="${WORKER_CONCURRENCY:-2}"
    ;;
  scheduler)
    exec /app/app schedule:work
    ;;
  *)
    exec /app/app "$@"
    ;;
esac
