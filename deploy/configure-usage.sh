#!/bin/sh
# Read the API token from stdin, never from command arguments or logs.
set -eu
zone=$1
host=$2
config=${3:-/config/update.env}
printf '%s\n' "$zone" | grep -Eq '^[a-fA-F0-9]{32}$'
printf '%s\n' "$host" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9.-]*[A-Za-z0-9]$'
IFS= read -r token
case "$token" in ''|*[!A-Za-z0-9_./+=-]*) echo 'Invalid Cloudflare API token.' >&2; exit 1 ;; esac
umask 077
temporary=$(mktemp "${config}.XXXXXX")
trap 'rm -f "$temporary"' EXIT HUP INT TERM
if [ -f "$config" ]; then
    awk '!/^TOKENS_CLOUDFLARE_(API_TOKEN|ZONE_ID|HOST)=/' "$config" > "$temporary"
fi
printf 'TOKENS_CLOUDFLARE_API_TOKEN=%s\nTOKENS_CLOUDFLARE_ZONE_ID=%s\nTOKENS_CLOUDFLARE_HOST=%s\n' "$token" "$zone" "$host" >> "$temporary"
chmod 0600 "$temporary"
mv -f "$temporary" "$config"
echo 'Cloudflare usage settings saved.'
