# Deploy TokenCatalog

Requires a Linux host with systemd, Git, Docker Engine, and Docker Compose
2.24.4+. The updater can use up to 4 GiB of RAM. Go, Node.js, and Chromium run
inside the containers.

This setup publishes the site through a Cloudflare Tunnel (see
[Cloudflare setup](cloudflare.md) for DNS, DNSSEC, and agent discovery). Email
alerts via SMTP are optional.

## 1. Install

Keep the checkout at `/opt/tokens` and run:

```sh
sudo sh deploy/install.sh
```

This creates the data directories, config files (preserving existing settings),
and systemd units without starting them.

## 2. Configure the public URL and tunnel

Set the public collection URL (HTTPS with `/md3`, no trailing slash) in
`/etc/tokens/server.env`:

```sh
sudoedit /etc/tokens/server.env
```

```dotenv
TOKENS_PUBLIC_ORIGIN=https://tokencatalog.dev/md3
```

An empty value disables search indexing.

Create a dedicated Cloudflare Tunnel pointing `tokencatalog.dev` (empty path) to
HTTP service `tokens:8080`, then save its token in `/etc/tokens/cloudflared.env`:

```sh
sudoedit /etc/tokens/cloudflared.env
```

```dotenv
TUNNEL_TOKEN='YOUR_TUNNEL_TOKEN'
```

## 3. Configure email alerts (optional)

Edit `/etc/tokens/update.env` (leave empty to disable email):

```sh
sudoedit /etc/tokens/update.env
```

```dotenv
TOKENS_SMTP_HOST=smtp.example.com
TOKENS_SMTP_PORT=465
TOKENS_SMTP_USERNAME=sender@example.com
TOKENS_SMTP_PASSWORD='YOUR_SMTP_PASSWORD'
TOKENS_SMTP_FROM=sender@example.com
TOKENS_SMTP_TO=recipient@example.com
```

Port 465 uses TLS; port 587 uses STARTTLS. Keep `/etc/tokens` private.

## 4. Build and test notifications

```sh
sudo docker compose -f deploy/compose.yaml --profile update build --pull
sudo sh deploy/update.sh test-notification
```

Skip the notification test if email is disabled.

## 5. Capture and approve the first publication

```sh
sudo sh deploy/update.sh run
sudo sh deploy/update.sh status
```

The first capture stops at `needs_review` with the non-blocking
`initial_baseline` issue. Inspect the report using its run ID, then approve if
the counts look right:

```sh
sudo sh deploy/update.sh inspect "<run-id>"
sudo sh deploy/update.sh approve "<run-id>"
```

Do not approve a failed or incomplete capture.

## 6. Start the site and weekly updates

```sh
sudo systemctl enable --now tokens.service tokens-update.timer
sudo docker compose -f deploy/compose.yaml ps
sudo systemctl list-timers --all tokens-update.timer
```

`tokens.service` showing `active (exited)` is normal—it starts the Compose stack
and exits.

The default schedule is Sunday at 04:00 `Europe/Stockholm` (plus up to 15 min
jitter). To change it, run `sudo systemctl edit tokens-update.timer`, override
`OnCalendar=`, and restart the timer.

## Update the application

Pause scheduled updates and wait for any active run to finish:

```sh
sudo systemctl stop tokens-update.timer
sudo systemctl is-active tokens-update.service
```

Then rebuild and restart:

```sh
git pull
sudo sh deploy/install.sh
sudo docker compose -f deploy/compose.yaml --profile update build --pull
sudo systemctl restart tokens.service
sudo systemctl start tokens-update.timer
```

`tokens.service` rebuilds publication assets from the new image before starting
the server. Settings in `/etc/tokens` persist across updates.

## Browser tools

The server image bundles Material Motion Lab at `/tools/motion-lab/` (built from
`marmenlind/material-motion-lab`) and Carousel playground at
`/tools/carousel-playground/` (built from `marmenlind/carousel-motion-lab`) as
static files served through the same `tokens:8080` tunnel. `/tools/motion/`
redirects to `/tools/motion-lab/`.

- Health checks verify both tool entry pages alongside the catalog.
- GitHub deploys resolve each tool's `main` branch commit before building. For
  manual builds, set `TOKENS_MOTION_SOURCE` and `TOKENS_PLAYGROUND_SOURCE`
  (`<repo-url>#<commit-sha>` or local paths) in a Compose `--env-file`.
- `TOKENS_MOTION_URL` and `TOKENS_MOTION_LAB_URL` override navigation links in
  `/etc/tokens/server.env` (defaults match the bundled paths; reapply overrides
  after `configure-public-origin`).

## Manage from GitHub Actions

Run **Actions → Manage TokenCatalog → Run workflow** on `main`:

| Command | Action |
| --- | --- |
| `status` | Show containers, next update timer, and saved run reports |
| `logs` | Show recent website, tunnel, and update logs |
| `deploy` | Pull `main`, build catalog and tool images, build assets, and replace changed containers |
| `restart` | Restart website and tunnel without rebuilding or crawling |
| `crawl` | Run the update service with alerts and restart after publication |
| `inspect` | Show a saved run report (requires run ID) |
| `approve` | Publish a reviewed capture and restart (requires run ID) |
| `retry` | Retry a saved capture and restart if it publishes (requires run ID) |
| `test-notification` | Send a test email or webhook |
| `usage-report` | Generate a 30-day usage report in the summary and email it (leaves weekly checkpoint unchanged) |

Set `TOKENS_PUBLIC_ORIGIN=https://tokencatalog.dev/md3` as a **variable** (not a
secret) under **Settings → Environments → production → Environment variables**.
The deploy job writes it to `/etc/tokens/server.env` before restarting.

- **Push deploy:** A push to `main` whose tip commit starts with
  `Deploy production:` triggers deployment automatically.
- **Fresh capture on deploy:** Select **Capture fresh tokens during deploy** to
  crawl and build assets before swapping containers. If the capture stops at
  `needs_review`, inspect it and rerun `deploy` with that run ID.
- **Safety:** Deploy refuses dirty working trees, local commits, or rollbacks,
  pauses `tokens-update.timer` while running, and prunes unused Docker build
  cache above ~20 GB (`sudo docker builder prune --all --force --keep-storage 20GB`
  for manual runs).

### Self-hosted runner setup

1. In **Settings → Actions → Runners → New self-hosted runner** (Linux / x64),
   install into `~/actions-runner-tokens` as the `/opt/tokens` owner with
   `--name tokens-prod --labels tokens-prod`.
2. Start the runner service:

   ```sh
   sudo ./svc.sh install "$(id -un)"
   sudo ./svc.sh start
   sudo ./svc.sh status
   ```

3. Restrict the `production` environment to `main` and allow only the required
   sudo commands in `/etc/sudoers.d/tokens-actions` (replace `runner` with the
   runner's username; never run pull requests on this runner):

   ```sudoers
   runner ALL=(root) NOPASSWD: /usr/bin/docker, /usr/bin/sh /opt/tokens/deploy/install.sh, /usr/bin/sh /opt/tokens/deploy/update.sh *, /usr/bin/systemctl stop tokens-update.timer, /usr/bin/systemctl start tokens-update.timer, /usr/bin/systemctl start tokens-update.service, /usr/bin/systemctl restart tokens.service, /usr/bin/journalctl -u tokens-update.service -u tokens-update-failure.service -n 100 --no-pager
   ```

## Generated publication assets

Approved generations stay immutable. The offline `assets` Compose service reads
`current`, builds all six DTCG/CSS contexts and the site theme into a new
`.site-assets-*` directory, validates required tokens and embedded CSS bindings,
and atomically swaps `/var/lib/tokens/site-assets`.

`tokens.service`, weekly updates, and GitHub deploys run this automatically. For
a manual data update:

```sh
sudo sh deploy/update.sh build-assets
sudo docker compose -f deploy/compose.yaml restart tokens
```

If a build fails, the previous `site-assets` link and running server stay in
place; fix the build, rebuild assets, and restart. Verify after startup:

```sh
curl --fail https://tokencatalog.dev/md3/downloads/dtcg/light-default/tokens.tokens.json -o /tmp/tokens.tokens.json
curl --fail https://tokencatalog.dev/md3/downloads/dtcg/light-default/tokens.css -o /tmp/tokens.css
curl --fail https://tokencatalog.dev/md3/downloads/dtcg/light-default/report.json -o /tmp/tokens-report.json
```

Remove old `.site-assets-*` directories manually after verifying a restart,
keeping the active target and one previous build.

## Usage reports and README graphic

Traffic comes from Cloudflare's GraphQL Analytics API, including cached
responses. Reports cover the last **30 completed UTC days** and update weekly.
Each successful report retains complete daily Cloudflare totals in
`/var/lib/tokens-usage/usage.sqlite` for 400 days, separately from MCP activity.
The saved data includes token estimates and the sampling flag, scoped by zone
and hostname. Overlapping fetches replace each day rather than adding it again.
Include this database in backups.

The first report captures the latest 30 days. Month-over-month comparisons
appear automatically once all preceding 30 days are retained, roughly a month
later with weekly updates. A gap leaves the comparison hidden; missing days
are never treated as zero traffic. Current traffic still comes from Cloudflare,
whose Free zone retains 31 days. MCP comparisons use the separate 90-day local
history.

Set `TOKENS_CLOUDFLARE_API_TOKEN`, `TOKENS_CLOUDFLARE_ZONE_ID` and
`TOKENS_CLOUDFLARE_HOST` in `/etc/tokens/update.env`. The token needs
**Zone → Analytics → Read** for that zone; use a durable API token rather than
Wrangler's expiring OAuth credentials. Alternatively, add the token as the
`production` environment secret `TOKENS_CLOUDFLARE_API_TOKEN` on GitHub. The
usage-graphic workflow installs it into the server's private configuration from
stdin, preserving existing SMTP settings. Its zone defaults to tokencatalog.dev;
`TOKENS_CLOUDFLARE_ZONE_ID` can override that as an environment variable.
The usage container reads this file for both scheduled jobs. The graphic job
also checks its MCP count against an independent read of the production database.

Traffic is filtered to the configured hostname and excludes Cloudflare
subrequests. Page views count successful HTML and Markdown GET responses.
Popular-resource rankings also include the site's plain-text guides, JSON/linkset
discovery documents, API data, downloads and sitemap/robots files. Agent guides
and discovery aliases are grouped under For agents; API, Downloads and Discovery
remain separate. Static assets do not enter these rankings. Sampled results
are identified. The showcase graphic presents usage rather than operational
cache/error figures; those remain in the text report.

Estimated tokens shared combines successful token-page, download and API
requests with token counts from the current publication, plus tokens returned
through MCP. MCP tool-call counts remain a separate metric. HTML weights use the
page's default token table or its explicitly addressed token set, rather than
assuming that every page contains an entire subject. JSON weights use the
published subject or collection, and canonical DTCG JSON/CSS exports use their
actual token counts. All matching response paths contribute, not just the
popular-pages chart. This is a response-weighted estimate: query-selected
filters and historical publication changes can change actual response sizes.

Custom exports record their actual token count, including dependencies and
all selected contexts in ZIPs. Report/summary responses contribute zero tokens.
Successful responses, including origin-cache hits, supply an average token count
per custom export; Cloudflare request counts apply that average to edge deliveries.
If the period has no origin samples, calibration uses retained export samples.
MCP records each successful `get_tokens` result once, rather than counting both
its text and structured representations. These measurements begin after deployment;
old custom-export sizes and MCP payload counts cannot be reconstructed from call
counts alone. Both measurements use the same report period as traffic and remain
separate from local HTTP request totals.

The usage container mounts the current publication and assets read-only and
reads `TOKENS_PUBLIC_ORIGIN` from `server.env` to preserve the site's base path.
It does not request public pages or downloads to calibrate its estimate. Local
commands can set `TOKENS_USAGE_PUBLICATION_DIR`, `TOKENS_USAGE_ASSETS_DIR` and
`TOKENS_PUBLIC_ORIGIN` to their corresponding publication, assets and site URL.

MCP activity remains separate and comes from the server's 90-day hourly
aggregates in `/var/lib/tokens-usage/usage.sqlite`. No IPs, cookies, query text
or MCP arguments are recorded there. Local HTTP counters remain available for
diagnostics and are not added to Cloudflare totals. MCP comparisons appear only
when recording covers both periods without lost records. Missing baselines
leave the graphic's comparison badges hidden.

Collection errors stop the report instead of substituting origin totals. A
failed weekly collection does not advance the email checkpoint. Cloudflare's
retention/query windows are checked before querying; they can be shorter than
the local 90-day history. On the current Free zone, retention is 31 days and a
single query can span 30 days.

```sh
sudo sh deploy/usage.sh --since 30d
sudo sh deploy/usage.sh --since 30d --send
sudo sh deploy/usage.sh --since 30d --svg > usage.svg
# Local CLI: write both explicit palettes from one report
tokens usage --since 30d --svg-dir ./usage-graphics
```

- **Weekly email digest:** Enable `sudo systemctl enable --now tokens-usage.timer`
  (runs Mondays at 09:00 `Europe/Stockholm`, requires SMTP in `update.env`).
  The checkpoint prevents repeat sends; missed runs do not stretch the report
  beyond 30 days.
- **README usage graphic:** **Actions → Update usage graphic** runs Mondays at
  09:15 UTC on `tokens-prod` and commits `docs/images/usage-light.svg` and
  `usage-dark.svg` to `main`. Both are 880 × 434 SVGs from the same report. The
  README uses a `<picture>` element to follow GitHub's light or dark theme.
  This workflow generates graphics only; it does not run browser tests.

## Troubleshooting

```sh
sudo docker compose -f deploy/compose.yaml ps -a
sudo docker compose -f deploy/compose.yaml logs --tail=80 tokens cloudflared
sudo journalctl -u tokens-update.service -u tokens-update-failure.service -n 100 --no-pager
```

- **Website missing:** Approve the first capture, then start `tokens.service`.
- **Tunnel errors:** Check `TUNNEL_TOKEN` and the `tokens:8080` service URL.
- **Exit 137:** Out-of-memory kill; check kernel logs (updater limit is 4 GiB).
- **Chromium errors:** Run `sudo sh deploy/test-containers.sh` without disabling the sandbox.
- **No scheduled runs:** Enable `tokens-update.timer`.
- **No email:** Run `test-notification` and check `/etc/tokens/update.env`.

See [updates and recovery](updates.md) for review, retries, and backups, and
[Cloudflare setup](cloudflare.md) for DNS-AID, DNSSEC, and bot/caching settings.
