#!/bin/sh
# Starts the app or the worker in the image, after bringing the database up to date.
set -eu
cd /app

if [ "$(id -u)" = 0 ]; then
    mkdir -p storage
    find storage ! -user 1000 -exec chown 1000:1000 {} +
    exec su-exec 1000:1000 "$0" "$@"
fi

case "${1:-serve}" in
serve | queue:work)
    mkdir -p storage/app storage/framework storage/logs
    # The app and the worker start together, but only one of them may do this at a time.
    exec 9>storage/update.lock
    flock 9
    /app/print-jobs database:backup
    /app/print-jobs migrate --force
    [ "${1:-serve}" != serve ] || /app/print-jobs owner:link
    exec 9>&-
    ;;
esac

exec /app/print-jobs "$@"
