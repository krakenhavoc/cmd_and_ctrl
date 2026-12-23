# Monitoring: dashboards and alerts

The game server and both app hosts report to a monitoring VM in the
HomeLab: Prometheus for metrics (kept a year), Loki for logs (30 days),
Grafana for the dashboards and Alertmanager for the Discord alerts. The
design is [ADR 0123](decisions/0123-monitoring-metrics-logs-dashboards-and-alerts.md).
How each app host ships its data is in
[environments.md, Monitoring agent](environments.md#monitoring-agent).
This page is about what you look at and what wakes you up.

Grafana is at <https://grafana.labxp.io>, through the lab gateway (HomeLab's
`gateway/`), and on the lab portal. That name is a record on the home network's
own DNS servers, not in public DNS, so it works only on the LAN or the VPN:
there is still no public hostname (ADR 0123 decision 6). The VM's own address,
port 3000, also answers from the LAN, for when the gateway is down. The
dashboards are in the `cmd_and_ctrl` folder.

| What | Where in this repo | Read by |
|---|---|---|
| Alert rules | [`deploy/monitoring/rules/*.yml`](../deploy/monitoring/rules/) | Prometheus on the monitoring VM |
| Rule unit tests | [`deploy/monitoring/rules/tests/`](../deploy/monitoring/rules/tests/) | CI only, never synced |
| Dashboards | [`deploy/monitoring/dashboards/*.json`](../deploy/monitoring/dashboards/) | Grafana on the monitoring VM, read-only |
| Alloy config | [`deploy/alloy/config.alloy`](../deploy/alloy/config.alloy) | Alloy on each app host, installed by CD |

The monitoring VM fetches `deploy/monitoring/` from **`main`** every 10
minutes. It checks the rules with `promtool check rules` and parses every
dashboard. If both pass, it swaps the files in and reloads Prometheus and
Grafana. If either fails, it keeps the last good copy and
`MonitoringConfigSyncFailing` fires within the hour. So a change on
`develop` is not live until it is promoted.

## Dashboards

Every dashboard has an `env` picker at the top: `prod` (the default) or
`dev`. The ⋯ `cmd_and_ctrl` link in the top bar opens the others with the
same env and time range. Every panel has a description: hover its title.

| Dashboard | Answers |
|---|---|
| **Overview** (`cmdctrl-overview`) | How many games are running and waiting now. How many players are connected, as humans or agents, signed in or as guests, plus spectators, bot seats and practice tables. How many accounts exist and how many played in the last day, 7 days and 30 days. Games created, started and ended per day, how they ended, how long they last, and new accounts per day. Which commit is running, how long since it started, and whether the site and the server are up. The Capacity row: the weighted table load and the live sockets against their caps, the requests turned away by reason ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md)), and the tables the idle sweep closed by kind (`cmdctrl_capacity_idle_closed_total`, [ADR 0211](decisions/0211-closing-idle-tables.md) §6; no alert, since a close is the system working). |
| **Growth** (`cmdctrl-growth`) | Usage over weeks, aggregate only. New and returning players in the last 7 days, week-over-week retention (of last week's players, the share who played this week), and signup cohorts (accounts created 1, 4 and 8 weeks ago who played in the last 7 days). Games per active player, seats per finished game and game length (turns and rounds). Weekly bars for players, retention, new accounts and games ended. How often a few features are used: practice and real tables started, rematches, statistics page loads, own-key AI seats added and their fallbacks to the built-in heuristic by reason. It has no shop-link click series: the server does not track the click (ADR 0179), and a text panel says so. The numbers come from the database every 5 minutes, so a panel can lag by that much. |
| **Server** (`cmdctrl-server`) | HTTP requests per route and status class, 5xx by route, latency (overall and the slowest routes). WebSocket connections by role, connects and disconnects, refused upgrades by reason, frames by type, and broadcast time. The database's size and its last in-process backup. The process's memory, CPU, goroutines and open files. |
| **Engine and bots** (`cmdctrl-engine`) | Actions per minute by type and seat kind (human, bot, agent, admin), rejections, and how long a commit holds the room lock. Effect errors. Restore-point age and rooms behind theirs. What the last boot restored, found ended, abandoned or degraded. What a deploy cost a live table (the Deploy cost row: boot to ready, the rewind per restored table, the first frame after boot, the shutdown flush and memory against tables; [how to read it](environments.md#reading-a-deploys-cost-from-the-metrics)). Bot decisions by layer and tier, decision time, and fallbacks by cause. Model calls by result, the timeout rate, call time and tokens. |
| **Hosts** (`cmdctrl-hosts`) | Whether the site's `/healthz` answers from outside. The off-site backup's age and last exit code. The config sync's age and last result. CPU, memory, load, disk free, disk I/O and network per host. The state of every watched systemd unit, and how often systemd restarted them. Pick `monitoring` in the env picker for the monitoring VM itself. |
| **Logs** (`cmdctrl-logs`) | Error and warning lines per minute by unit, and the lines themselves. WebSocket connects and disconnects per minute (a burst of disconnects with no deploy is a problem). What systemd said about our units. The shutdown census and the boot's restore pass. At the bottom, every line from one unit, filtered by any text, such as a `game_id`. |

Metrics carry no IDs, by design (ADR 0123 §3). To see the accounts or
tables behind a number, click its tile (next section). To follow one game
or one person through the logs, use the Logs dashboard's stream with the
ID as the search text, or Grafana's Explore with
`{env="prod", unit="cmd-and-ctrl.service"} | json | game_id="…"`.

### From a tile to the rows behind it

Most Overview tiles have an **Open in cmd_and_ctrl** link: click the tile
or bar and pick it. It opens the site's admin views
([ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md))
in a new tab, on the site for the env picked at the top: `cmd.labxp.io`
for `prod`, `cmd-dev.labxp.io` for `dev`. The host comes from the hidden
`site` variable, which reads it from the blackbox probe's target, so no
host is written in the dashboard.

| Tile | Opens |
|---|---|
| Active games, Waiting in the lobby, Games by state | `#/admin/games`, filtered to that state, unarchived (Games by state's practice series opens the practice tables) |
| Practice tables | `#/admin/games?practice=only` |
| Players connected, Spectators, Bot seats, Players connected by kind and account, Seats at active tables | `#/admin/live`: who is connected now, to which table, as a seat, a spectator or an admin |
| Registered accounts | `#/admin/accounts` |
| New accounts per day | `#/admin/accounts?sort=first_seen` |
| Accounts that played | `#/admin/accounts?played=1d`, `7d` or `30d`, one per bar |
| Games created, started and ended per day | `#/admin/games` |

The pages read the live database and the server's memory, not
Prometheus, so they can be a scrape (30 s) ahead of the tile. Live now's
totals and the accounts filter use the same code as the tiles, so a
difference is only that gap.

**You still sign in to the site.** Grafana passes no credential. The pages
answer only an admin: the admin token, or an allowlisted person with
admin mode on (`PUT /me/admin-mode`, ADR 0112 §2). In player mode you get
a message and no data; switch admin mode on and the page loads. Signed
out, you sign in and come back to the page. Once admin mode is on, the
site header has an **Admin** link to the same pages.

The pages are read-only. Archive, unarchive, replay and revoke-sessions
are the existing actions, linked from the table and account pages.
Server routes: [lobby.md, Admin views](lobby.md#admin-views-adr-0124).

Effect errors and the model timeout rate are panels, not alerts: each is
a reason to look, not to be paged.

## Alerts

All alerts go to one Discord channel, grouped by alert name and env. They
repeat every 4 hours while firing, and a message is sent when they
resolve. Every message names the env and, where there is one, the host.
On `dev` nothing is critical, and alerts a deploy could trip wait longer.

| Alert | Fires when | Severity | What to do |
|---|---|---|---|
| `SiteDown` | The monitoring VM's probe of `/healthz`, through Cloudflare, fails for 3 minutes (dev: 10). | prod critical, dev warning | If `ServerNotReporting` fired too, the server is down: see that row. If not, the server is fine and the path to it is broken: `systemctl status caddy cloudflared` on the host, then the Logs dashboard for those units. |
| `ServerNotReporting` | No metrics from the game server for 5 minutes: it is down while Alloy scrapes it, or nothing arrives from the host at all. | prod critical, dev warning | `systemctl status cmd-and-ctrl` and `journalctl -u cmd-and-ctrl -n 100` on the host. If the server is up, Alloy or the push path is down: see [Checking on it](environments.md#monitoring-agent). If the host does not answer, check the VM in Proxmox. |
| `ServerCrashLoop` | The server started 4 or more times in 15 minutes. A deploy starts it once. | prod critical, dev warning | The Logs dashboard's "What systemd says about the units" and `journalctl -u cmd-and-ctrl` show the panic or the fatal line. Fix forward, or promote a revert. |
| `UnitFailed` | `cmd-and-ctrl.service` or `cmd-and-ctrl-bot.service` is in `failed`: systemd hit the start limit (10 starts in 600 s) and gave up. The backup unit is left to `OffsiteBackupStale`. | prod critical (after 1 m), dev warning (after 5 m) | Read the unit's journal, fix the cause, then `sudo systemctl reset-failed <unit> && sudo systemctl restart <unit>` (see [Restarts and the start limit](environments.md#operating-notes)). |
| `RestoreAbandonedGames` | The last boot could not restore one or more tables from their restore points. It looks only in the 15 minutes after a start, then resolves by itself. | warning | The Logs dashboard's "Restores and the shutdown census" panel has one ERROR line per table with the reason. A file written by a newer build is kept for a roll-forward. The players of those tables lost their game. |
| `RestorePointLagging` | The oldest restore point among live tables is more than 10 minutes old, for 10 minutes. A deploy or crash now would rewind that table that far. | warning | Look for the table in the shutdown census lines of the next deploy, or hold the deploy. The cause is usually something on the stack the engine cannot capture yet ([ADR 0044](decisions/0044-surviving-a-deploy.md), [ADR 0041](decisions/0041-game-persistence.md)). |
| `RestoreDeferredGames` | The last boot left one or more tables on disk because the table-load cap was full ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md)). Their players read "game not found". Stays until they are restored (it repeats every 4 hours). | warning | See `cmdctrl_capacity_used{resource="table_load"}` on the Overview's Capacity row. Once load has freed up, `POST /admin/capacity/restore-deferred` brings them back without a restart ([lobby API](lobby.md#post-admincapacityrestore-deferred-admin-only)); otherwise raise `CMDCTRL_MAX_TABLE_LOAD` and restart. |
| `RestoreQuarantinedGames` | One or more tables were busy at the moment the server died in two of its last three crashes, so the boot left them on disk ([ADR 0244](decisions/0244-a-panic-costs-one-table.md)). Their players read "game not found". Stays until they are released. | warning | The boot's ERROR lines name the tables and the crash. Find what killed the process (`journalctl -u cmd-and-ctrl`: a stack overflow, an out-of-memory kill, a concurrent map write) and fix it, then `POST /admin/games/{id}/release-quarantine` ([lobby API](lobby.md#post-admingamesidrelease-quarantine-admin-only)). |
| `PanicRecovered` | The server recovered from a panic in the last 15 minutes. The message says where. The table was put back as it was, or closed with its files kept ([ADR 0244](decisions/0244-a-panic-costs-one-table.md)). | warning | It is a bug: the ERROR line `panic recovered` has the stack and the table. `cmdctrl_tables_closed_by_panic_total` says whether tables were closed; a restart or `POST /admin/capacity/restore-deferred` brings those back. |
| `CapacityHigh` | A capped resource (`table_load` or `ws_connections`) has been over **80%** of its cap for 10 minutes. A cap that is off (limit 0) never fires. At 100% new tables, bot seats or newcomers are turned away. **A first guess**, not a measured threshold: the first weeks of prod data should move it. | warning | The Overview's Capacity row shows load against the cap and what was refused by reason. If it is real demand, nothing to do but watch; raise the cap only against CPU and memory on the Hosts dashboard. If it is stuck high with nobody playing, look at `GET /admin/live` for tables nobody is at. |
| `PlayerReportFiled` | A player report was stored in the last 15 minutes (prod only; `increase(cmdctrl_player_reports_total[15m]) > 0`). The window is a first guess. The message carries no name or reason on purpose. | warning | Open **Reports** in the admin views ([ADR 0075](decisions/0075-table-settings-and-host-controls.md) §2.6). Read it, then act or dismiss it. |
| `HighErrorRate` | More than **5%** of requests to a prod server were answered 5xx for 5 minutes, with at least 20 requests in that window. A first guess. | critical | The Server dashboard's request panels show which route; the Logs dashboard has the ERROR lines. A bad deploy: promote a revert. |
| `HighLatency` | A prod route's p95 time to serve is over **2 s** for 10 minutes, with at least one request every 20 s on it (the WebSocket is not timed). A first guess. | warning | The message names the route. A slow card or deck route is usually the disk or the Scryfall dump; a slow `/games` route, the database or the table-load cap (`CapacityHigh`). |
| `RateLimitSpike` | A prod server answered over **100** requests 429 in 5 minutes, for 5 minutes running. A first guess. | warning | `cmdctrl_http_rate_limited_total` by `route` shows which limiter. One client hammering is a Cloudflare rule; real players hitting it means the limit is too tight. |
| `AuthFailures` | 3 or more Discord sign-ins failed on prod in 10 minutes (`cmdctrl_auth_failures_total`, by `reason`). A person who lacks the role is not a failure. A first guess. | warning | `oauth_exchange` / `oauth_profile`: Discord's status, or the client id and secret. `gate_check`: Discord did not answer the sign-up gate's role check, and sign-in fails closed. `signin_record`: the database (check `DiskFilling`). |
| `BotModelSpendHigh` | The hosted-model weighted-token count is over **80%** of the daily or monthly cap for 5 minutes (a cap that is off is ignored). A weighted token is a micro-dollar at list price ([ADR 0184](decisions/0184-weighted-model-budget-and-a-share-per-table.md)), so the ratio is the share of the dollar cap used; it is not an invoice. A first guess. | warning | `GET /admin/bot/model` has the figures. Raise `CMDCTRL_BOT_MODEL_DAILY_TOKENS` / `_MONTHLY_TOKENS` and restart, or let the cap do its job: at 100% the model tiers stop. |
| `BotModelBlocked` | The spend guard has refused model calls for 15 minutes on prod: a cap is reached, or the kill switch is off. One table reaching its own share does not set it. Model bots play the heuristic meanwhile. | warning | `GET /admin/bot/model` says which. If it is the kill switch and that was a mistake, `PUT /admin/bot/model` with `{"enabled": true}`. |
| `BotSeatWedged` | A bot seat has had a legal move for over **2 minutes** and played none (`cmdctrl_bot_seat_owed_seconds_max`). Prod critical after 1 m, dev warning after 5 m. | prod critical, dev warning | Its table is waiting. `GET /games/{id}/bot/stats` and the Logs dashboard's bot WARN lines ("run out of answers", "TIMED OUT"). Archive the table to free its players ([#544](https://github.com/krakenhavoc/cmd_and_ctrl/issues/544) is the known shape). |
| `BotFallbackRising` | Over **10%** of a tier's decisions on prod were runner fallbacks (`timeout`, `policy-error`, `out-of-range`) for 10 minutes, at least 10 of them in 15 minutes. The model funnel's own `model-*` fallbacks are a dashboard panel. A first guess. | warning | `cmdctrl_bot_fallbacks_total` by `cause`. `timeout` on a model tier: the model is slow (see `CMDCTRL_BOT_MAX_THINK`). `policy-error` or `out-of-range`: a bug in a policy; the decision log shows the window. |
| `OffsiteBackupStale` | The nightly off-site backup last succeeded more than 36 hours ago (`cause=stale`), its last run exited non-zero (`cause=failed`), or prod has reported no backup timestamp at all for 2 hours (`cause=missing`). | warning | `journalctl -u cmd-and-ctrl-backup` and `systemctl list-timers cmd-and-ctrl-backup.timer` on the host. A deploy with missing R2 values disables the timer, which shows here as stale. Runbook: [Backups](environments.md#backups). |
| `DiskFilling` | A real filesystem (not tmpfs or overlay) on any host, the monitoring VM included, has under 15% free for 15 minutes. | warning | `df -h` and `sudo du -xh --max-depth=2 <mountpoint> \| sort -h \| tail` on the host. On an app host, look at the data directory (`replays/`, `bugreports/`, `restore/`, the Scryfall and image caches). On the monitoring VM, Prometheus's `retention.size` and Loki's retention are the levers (HomeLab). |
| `MonitoringConfigSyncFailing` | The monitoring VM has not applied `deploy/monitoring/` from `main` for more than an hour. It keeps serving the last good copy. | warning | Usually something on `main` that `promtool check rules` refuses or a dashboard that does not parse: run the checks below on `main`. Otherwise read the config-sync timer's journal on the monitoring VM. |

`SiteDown` and `ServerNotReporting` both depend on the monitoring VM.
If the whole Proxmox node is down, neither can fire, and the
[uptime watcher](environments.md#uptime-watcher), a GitHub Actions cron,
is what reports it. It does not curl the sites (Cloudflare challenges
GitHub runners). It watches a heartbeat the monitoring VM writes every 5
minutes, and opens a `` `monitoring` heartbeat lost `` issue and posts to
Discord when it is more than 20 minutes old.

## Changing a dashboard

The dashboards are provisioned read-only, so an edit in Grafana cannot be
saved over them. The JSON in this repo is the source.

1. Open the dashboard in Grafana, then **Edit → Save dashboard → Save as
   copy** into the **Scratch** folder. Change the copy until it is right.
2. Export it: **Export → Export as JSON**, with **Export the dashboard to
   use in another instance** (the external-sharing switch) **off**. With it
   on, datasources become `${DS_…}` inputs, which file provisioning
   cannot resolve and the CI check refuses.
3. Replace the file in `deploy/monitoring/dashboards/` with the export, then
   put back the original `uid` and `title` (the copy got new ones) and
   delete the top-level `id`. Keep the uid stable: links and bookmarks
   use it.
4. Run the checks below, open a PR into `develop`, and merge it.
5. It goes live when `develop` is promoted to `main`, within 10 minutes of
   the promotion. Delete the Scratch copy then.

A new dashboard follows the same steps, with a new uid starting
`cmdctrl-`, the `cmd_and_ctrl` tag, and an `env` variable. Name
datasources by uid only: `prometheus`, `loki` or `alertmanager`.

## Adding a metric

A metric starts in the server: read the package doc in
[`server/internal/metrics/doc.go`](../server/internal/metrics/doc.go)
(event counters vs. state collectors, and the closed label sets that
`TestMetricLabelsAreClosedSets` enforces). Once it is registered, a
dashboard or rule can use it. The name check below fails if a panel or a
rule names a `cmdctrl_` metric the server does not register, so a rename
in the server must update the dashboards in the same PR.

Metrics that other jobs write to the textfile directory
(`cmdctrl_offsite_backup_*`, `cmdctrl_monitoring_sync_*`) are not the
server's. They are listed by name in `textfileMetrics` in
[`server/cmd/server/monitoring_config_test.go`](../server/cmd/server/monitoring_config_test.go);
add a new one there.

## Adding an alert

1. Add the rule to a file in `deploy/monitoring/rules/`. Give it
   `severity: critical` or `warning`, and a `summary` and `description`
   that name `{{ $labels.env }}` and, where the series has one,
   `{{ $labels.host }}`. Two rules with the same name and the same labels
   fail `promtool check rules` (its duplicate-rule lint), so a prod/dev
   pair must differ in a label, such as `severity`.
2. Add a test group for it in `deploy/monitoring/rules/tests/`: at least
   one case where it fires, with its exact labels and annotations, and one
   where it does not.
3. Add a row to the alert table above with what to do when it fires.

## Checks

CI's `monitoring-config` job runs on any PR that touches
`deploy/monitoring/` or `deploy/alloy/`, with the pinned upstream images:

- `promtool check rules` and `promtool test rules` (`prom/prometheus:v3.15.0`, the monitoring VM's version);
- every dashboard parses as JSON;
- `alloy fmt --test` and `alloy validate` on the Alloy config (`grafana/alloy:v1.20.1`, the hosts' pin).

The server's tests (`server-test`) also run on those PRs, and two of them
read `deploy/monitoring/`:

- `TestMonitoringConfigNamesRegisteredMetrics`: every `cmdctrl_` name in a
  rule file or a dashboard is one the server registers, or a textfile
  metric. The server's names come from `Describe` on
  `metrics.Collectors()` and on every state collector `registerGameMetrics`
  registers, so a counter nothing has incremented still counts.
- `TestMonitoringDashboardsAreProvisionable`: every dashboard parses, has
  a unique `cmdctrl-` uid and title and an `env` variable, and names only
  the three datasource uids.

To run them before pushing, from the repo root:

```sh
docker run --rm -v "$(pwd):/repo:ro" -w /repo --entrypoint promtool prom/prometheus:v3.15.0 \
  check rules deploy/monitoring/rules/cmdctrl.yml
docker run --rm -v "$(pwd):/repo:ro" -w /repo --entrypoint promtool prom/prometheus:v3.15.0 \
  test rules deploy/monitoring/rules/tests/cmdctrl_test.yml
docker run --rm -v "$(pwd)/deploy/alloy:/alloy:ro" --entrypoint alloy grafana/alloy:v1.20.1 \
  fmt --test /alloy/config.alloy
scripts/go-docker.sh test ./cmd/server/ -run Monitoring
```
