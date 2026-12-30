#!/bin/sh
# Runs on the NAS as root. deploy.sh uploads it and starts it.
set -eu
upload=$(cd "$(dirname "$0")" && pwd)
target=$1

mkdir -p "$target/data/app" "$target/data/framework" "$target/data/logs" "$target/tailscale" "$target/tailscale-state" "$target/backups"
cp "$upload/compose.yaml" "$target/compose.yaml"
cp "$upload/funnel.json" "$target/tailscale/funnel.json"
cp "$upload/env" "$target/.env"
chown 1000:1000 "$target/.env" "$target/data" "$target/data/app" "$target/data/framework" "$target/data/logs"
chmod 600 "$target/.env"
chmod 700 "$target/data" "$target/backups" "$target/tailscale-state"

cd "$target"
echo "Downloading the newest version..."
docker compose pull

if [ -f data/database.sqlite ]; then
    echo "Backing up the database..."
    docker compose stop app worker
    backup="backups/$(date +%Y-%m-%d-%H%M%S)"
    mkdir "$backup"
    cp -p data/database.sqlite* "$backup/"
    # The ten newest backups stay.
    ls -1d backups/20* | sort -r | tail -n +11 | xargs -r rm -rf
fi

echo "Starting..."
if ! docker compose up -d --remove-orphans; then
    docker compose logs --tail 30 migrate app
    exit 1
fi
docker compose ps
echo
docker compose exec -T app /app/print-jobs owner:link
