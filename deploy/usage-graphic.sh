#!/usr/bin/env bash
set -euo pipefail

cd /opt/tokens

KEY_PATH="${TOKENS_USAGE_GRAPHIC_KEY:-/etc/tokens/usage_graphic_key}"
REPO_URL="${TOKENS_USAGE_GRAPHIC_REPO:-git@github.com:marmenlind/TokenCatalog.git}"

if [[ ! -r "$KEY_PATH" ]]; then
  echo "Missing deploy key: $KEY_PATH" >&2
  exit 1
fi

staging=$(mktemp -d)
trap 'rm -rf "$staging"' EXIT

/usr/bin/docker run --rm -i --read-only --network none --cap-drop ALL \
  --security-opt no-new-privileges:true \
  --mount type=bind,src=/var/lib/tokens-usage,dst=/usage,readonly \
  --entrypoint node tokens-assets:local --experimental-sqlite - \
  < deploy/verify-usage.mjs > "$staging/mcp.json"
cat "$staging/mcp.json"

/usr/bin/docker compose -f /opt/tokens/deploy/compose.yaml --profile usage \
  run --rm --no-deps --entrypoint /bin/sh usage -ec \
  'tokens usage --since 30d --svg-dir /tmp/graphics; tar -C /tmp/graphics -cf - usage-light.svg usage-dark.svg' \
  | tar -xf - -C "$staging"

export USAGE_GRAPHICS_DIR="$staging"
python3 - <<'PY'
import json
import os
from pathlib import Path
import xml.etree.ElementTree as ET

directory = Path(os.environ['USAGE_GRAPHICS_DIR'])
mcp = json.loads((directory / 'mcp.json').read_text())
for theme in ('light', 'dark'):
    root = ET.parse(directory / f'usage-{theme}.svg').getroot()
    assert root.tag == '{http://www.w3.org/2000/svg}svg'
    texts = [node.text for node in root.findall('{http://www.w3.org/2000/svg}text')]
    expected = format(mcp['totalCalls'], ',') if mcp['trackingStarted'] else '—'
    assert texts[texts.index('MCP tool calls') + 1] == expected, 'Graphic differs from retained MCP totals'
print(f"Verified both themes against {mcp['totalCalls']:,} production MCP tool calls.")
PY

export GIT_SSH_COMMAND="ssh -i $KEY_PATH -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=accept-new"
git clone --depth 1 --branch main --single-branch "$REPO_URL" "$staging/repo"
mv "$staging"/usage-{light,dark}.svg "$staging/repo/docs/images/"

cd "$staging/repo"
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git add -- docs/images/usage-light.svg docs/images/usage-dark.svg
if git diff --cached --quiet; then
  echo "Usage graphic is unchanged."
  exit 0
fi
git commit -m 'Update monthly usage graphic'
git push origin HEAD:main
