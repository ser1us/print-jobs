#!/usr/bin/env bash
# Installs the app on the NAS, or updates it to the newest published image:
#   ./deploy/deploy.sh user@nas-address
set -euo pipefail
cd "$(dirname "$0")/.."

nas=${1:?"Usage: ./deploy/deploy.sh user@nas-address"}
target=${NAS_DIR:-/volume1/docker/print-jobs}
port=${NAS_PORT:-22}
env=.env.production

[ -f "$env" ] || { echo "$env is missing."; exit 1; }
missing=()
for name in APP_KEY APP_URL SPOOLMAN_URL ADMIN_EMAILS GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET TS_AUTHKEY; do
    grep -qE "^$name=\"?[^\"[:space:]]" "$env" || missing+=("$name")
done
if [ ${#missing[@]} -gt 0 ]; then
    echo "Fill these in first, in $env: ${missing[*]}"
    exit 1
fi

work=$(mktemp -d)
ssh=(ssh -p "$port" -o ControlMaster=auto -o "ControlPath=$work/ssh" -o ControlPersist=15m "$nas")
trap '"${ssh[@]}" -O exit 2>/dev/null || true; rm -rf "$work"' EXIT

echo "Connecting to $nas..."
echo "Uploading the settings..."
upload=$("${ssh[@]}" 'umask 077; mktemp -d "$HOME/print-jobs-upload.XXXXXX"')
send() { "${ssh[@]}" "cat > '$upload/$1'"; }
send compose.yaml < deploy/compose.yaml
send funnel.json < deploy/tailscale/funnel.json
send install.sh < deploy/install.sh
send env < "$env"

echo "Installing. The NAS may ask for your password..."
result=0
"${ssh[@]}" -t "sudo sh '$upload/install.sh' '$target'" || result=$?
"${ssh[@]}" "rm -rf '$upload'"
[ "$result" -eq 0 ] || { echo "The installation failed."; exit "$result"; }

echo "Done: $(sed -n 's/^APP_URL=//p' "$env" | tr -d '"')"
