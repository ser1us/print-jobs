#!/bin/sh
# Runs on the NAS as root. deploy.sh uploads it and starts it.
set -eu
upload=$(cd "$(dirname "$0")" && pwd)
target=$1

mkdir -p "$target/data" "$target/tailscale-state" "$target/backups"
cp "$upload/compose.yaml" "$target/compose.yaml"
cp "$upload/env" "$target/.env"
chmod 600 "$target/.env"
chmod 700 "$target/data" "$target/backups" "$target/tailscale-state"

cd "$target"
echo "Downloading the newest version..."
docker compose pull

if [ -f data/database.sqlite ]; then
    echo "Backing up the database..."
    docker compose down
    backup="backups/$(date +%Y-%m-%d-%H%M%S)"
    mkdir "$backup"
    cp -p data/database.sqlite* "$backup/"
    # The ten newest backups stay.
    ls -1d backups/20* | sort -r | tail -n +11 | xargs -r rm -rf
fi

echo "Starting..."
if ! docker compose up -d --remove-orphans; then
    docker compose logs --tail 30 setup migrate app
    exit 1
fi
docker compose ps
echo
docker compose logs --no-log-prefix migrate
