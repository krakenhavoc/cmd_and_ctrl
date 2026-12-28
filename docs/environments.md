# Environments

Two VMs on the same Proxmox node, identical below the fqdn. Rationale in
[ADR 0023](decisions/0023-develop-environment.md).

| | production | develop preview |
|---|---|---|
| Branch | `main` | `develop` |
| URL | `https://cmd.labxp.io` | `https://cmd-dev.labxp.io` |
| VM | `cmd-and-ctrl` | `cmd-and-ctrl-dev` |
| `CMDCTRL_ENV` | `prod` | `dev` |
| Actions variable | `CMDCTRL_HOST` | `CMDCTRL_DEV_HOST` |
| Discord bot | yes — binary, unit and `bot.env` from CD; [deploy/README.md](../deploy/README.md#discord-bot-production-only) | **never** (see below) |
| Dev features | none, unconditionally | all, by default |

Everything else is the same on both: `/opt/cmd_and_ctrl` for artifacts,
`/var/www/cmdctrl-client` for the client, `/etc/cmd_and_ctrl/env`,
`/var/lib/cmd_and_ctrl/data` on a dedicated disk, the `cmdctrl` user,
`cmd-and-ctrl.service`, and `127.0.0.1:8080` behind Caddy.

That sameness is the point. The CD recipe that deploys the preview is
the recipe that deploys production, with only the target host swapped,
so a preview deploy rehearses the real thing rather than a lookalike.

## Branch flow

```
feat/* ──PR──► develop ──deploy──► cmd-dev.labxp.io
                  │
                 PR
                  ▼
                main ──deploy──► cmd.labxp.io
```

Feature branches PR into `develop`, with `cmdctrl-ci` required. `main`
is still the repo's default branch, so pass `--base develop` to
`gh pr create`.

There is no merge queue. GitHub offers one only on organization-owned
repositories and this one is user-owned, so the `merge_group` trigger
in `ci-cd.yml` (#430) never fires. Two PRs that are each green against
a stale `develop` can still break it together; `develop` breaking is
what the preview is for, and it is caught before promotion rather
than on the live table.

That is why a push to `develop` runs CI again even though its PR
passed: it is the first run that tests the merged tree. It does not
hold up the preview, though. `ci-cd.yml` runs `build`, `server-check`,
`server-test` (eight shards, one runner each, #2766) and `client` as
parallel jobs, `cmdctrl-cd-dev` deploys
as soon as `build` is done, and the tests finish behind it. A push to
`main` waits for all of CI (`cmdctrl-cd-prod` needs `cmdctrl-ci`).
On a PR, `changes` skips the Go jobs when only `client/` or
`tests-e2e/` changed, and the client job when neither did.
`cmdctrl-ci` is a small job that passes when the others passed or
were skipped, so it stays the one required check.

The CI jobs (`changes` through `census-publish`) and every nightly test
job run on GitHub-hosted `ubuntu-latest` runners (#1433, #3335), which
are free for a public repository. The self-hosted runners do only what
needs the LAN: the two CD jobs and the Scryfall refresh. No test code
runs on them, because they hold the deploy credentials; see
[Runners and credentials](#runners-and-credentials). Two safeguards
keep the hosted jobs free:

- If the repository is ever made private, the CI jobs go back to
  `self-hosted` automatically.
- Setting the repository variable `CI_RUNNER` to `self-hosted` moves
  them back on purpose, without a PR.

Keep `CI_RUNNER` to a standard label. Larger-runner labels are billed
even on public repositories.

Promotion is a PR into `main` from a `promote/<date>` branch, or from
`develop` itself, merged with a **merge commit** —
the only method `main` allows. A squash would give `main` a commit
`develop` does not have, and the two drift further apart with every
promotion.

**Cut a `promote/<date>` branch from a green develop commit** (#7517).
With `develop` as the head, every merge into it restarts the promotion's
checks; a cut branch stays where it is:

```bash
git fetch origin && git push origin <develop commit>:refs/heads/promote/$(date +%F)
```

Pick a commit whose `cmdctrl-ci` is green, then open the PR from that
branch into `main`. `promotion-guard` refuses it if the branch holds a
commit `develop` does not have, so never commit to one: a fix goes to
`develop`, and a new branch is cut (add `-2` for a second one that day).
GitHub deletes the branch after the merge.

Hotfixes may PR straight into `main` from a `hotfix/*` branch. Then
open a `main` → `develop` PR so `develop` never falls behind.

### Merge methods

| PR | Method | Enforced |
|---|---|---|
| `feat/*`, `fix/*`, … → `develop` | squash | convention |
| `promote/*` or `develop` → `main` (promotion) | merge commit | ruleset |
| `hotfix/*` → `main` | merge commit | ruleset |
| `main` → `develop` (hotfix back-merge) | merge commit | convention |

**Squash into `develop`** so each PR is one commit carrying its PR
number, revertable in one `git revert`, without a branch's worth of
"address review" commits.

**Merge commits everywhere else** so no commit is ever copied between
the two branches. A merge commit keeps `develop` an ancestor of `main`,
and `git log --first-parent main` reads as the list of releases.

**The back-merge is the one to watch.** `develop` allows both methods,
so GitHub will offer squash there too. A squashed back-merge gives
`develop` a copy of the hotfix rather than `main`'s commit. That merges
cleanly until `develop` touches the same lines, and then the next
promotion conflicts over a change both branches already have. `develop`
is not squash-only for exactly this reason: that would force the
back-merge to squash.

The rulesets enforce this. `main` requires `promotion-guard`, which
fails any PR whose head is not `develop`, `hotfix/*`, or a `promote/*`
branch holding only commits of `develop`. If it fires on
yours, retarget it: `gh pr edit <n> --base develop`. Dependabot's PRs
are moved for you; see [Dependabot PRs](#dependabot-prs). Neither
branch accepts direct pushes.

### Dependabot PRs

Dependabot opens two kinds of PR. Version updates, which only bump the
GitHub Actions pins, go to `develop` because `.github/dependabot.yml`
sets `target-branch`. Security updates for Go and npm ignore that
setting and always open against the default branch, `main`, where
`promotion-guard` fails them (#4553).

`dependabot-retarget.yml` moves them (#4661). Every hour it sweeps the
open Dependabot PRs into `main`: it changes each one's base to `develop`,
pushes an empty commit to the PR's branch and leaves a comment. The
empty commit gives the PR a new head, and the `synchronize` it fires
runs `ci-cd.yml` against `develop`. Without it, the only `cmdctrl-ci`
result would be the one from `main`. The commit message carries
`[dependabot skip]`, so this commit is never what stops Dependabot
from rebasing the PR.

GitHub holds runs started by a workflow's own token. Someone with write
access opens the PR and clicks **Awaiting approval**, then **Approve
workflows to run**. Once `cmdctrl-ci` is green, the PR merges like any
other.

If the workflow's comment reports a failure, or no run is waiting for
approval, run `gh pr update-branch <n>` from a maintainer's login. It
merges `develop` into the branch, and the push starts CI with no
approval needed.

Two things that look like fixes but aren't:

- **Closing and reopening the PR.** Closing records an ignore for that
  version, and Dependabot deletes the closed PR's branch within seconds.
  Once the branch is gone the PR can't be reopened.
- **`gh run rerun`.** It replays the original event, base `main`
  included, so `promotion-guard` fails again.

The workflow runs on a schedule (and on `workflow_dispatch`, a dry run
by default, to sweep now). It used to run on `pull_request_target`, but
since 2026-12-03 every `pull_request_target` run here ends in
`startup_failure` (#6532); a scheduled run's `GITHUB_TOKEN` gets the
job's `contents: write` and `pull-requests: write` without it. Schedules
run only from `main`, so a change to it takes effect at the next
promotion. It holds a write token, so it never checks out or runs the
PR's code. Its header lists the other ways of starting CI and why each
one fails.

## The host is Terraform

Both VMs, the develop Cloudflare tunnel, its ingress config and its DNS
record live in
[krakenhavoc/HomeLab](https://github.com/krakenhavoc/HomeLab) under
`terraform/deployments/cmd-and-ctrl/`. There is no provisioning script and
nothing to run by hand: a `terraform apply` builds the VM, cloud-init
writes the env file, the systemd unit and a first-boot placeholder
Caddyfile, and cloudflared registers itself.

To change the host — the memory size, the disk layout, a boot-time env
var — edit `templates/setup-cmd_and_ctrl.yaml.tftpl` or the tfvars and
apply. Do not edit files on the box; a rebuild reverts them, which is
exactly how production ended up serving Discord OAuth from a Caddyfile
that the template did not contain.

**Exceptions owned by this repo and installed by the CD job on every
deploy.** Caddy's routing table is
[`deploy/Caddyfile`](../deploy/Caddyfile) — cloud-init writes only the
first-boot placeholder and cannot update a running host, since the VM
carries `ignore_changes` on its cloud-init. Server env vars are written
by `scripts/set-server-env.sh` from the "Sync server env" steps. On
production only, the Discord bot's binary directory, its systemd unit
and `/etc/cmd_and_ctrl/bot.env` come from the bot steps. On both hosts,
the off-site backup's units, `restic` itself (on a host built before
HomeLab#58) and `/etc/cmd_and_ctrl/backup.env` come from "Ensure
off-site backup" (see [Backups](#backups)). On both hosts, Grafana
Alloy (the package, its apt repository, `/etc/alloy/config.alloy`,
`/etc/alloy/env`, its unit drop-in) and `/var/lib/cmdctrl-metrics` come
from "Ensure monitoring agent" (see [Monitoring agent](#monitoring-agent)).
Change any of them here, not in HomeLab.

The bot leaves one exception to "nothing to run by hand": creating the
`cmdctrl-bot` user and enabling the unit on production. The HomeLab
template does not create the user yet (the HomeLab half of #249), so
these steps are needed on the running production VM and **again after
every rebuild of production**, until the template does. A rebuilt host
without them still deploys green, with no bot; once the
`CMDCTRL_DISCORD_BOT_TOKEN` secret is set, CD flags it with a
`::warning::` pointing back at the steps. See
[deploy/README.md](../deploy/README.md#one-time-host-setup-repeat-after-every-rebuild).

### SSH host keys

Every job that SSHes to a VM (the two deploys and the weekly Scryfall
refresh) checks the host's key against a repo variable (#1739):

| Variable | Host |
|---|---|
| `CMDCTRL_HOST_KEY` | production (`CMDCTRL_HOST`) |
| `CMDCTRL_DEV_HOST_KEY` | the develop preview (`CMDCTRL_DEV_HOST`) |

`scripts/pin-host-key.sh` writes the variable into a `known_hosts`
file private to the job and connects with `StrictHostKeyChecking=yes`
against that file only. Nothing reads a runner's own
`~/.ssh/known_hosts`. That matters because these jobs can run on any
runner labelled `deploy`, and before this each runner held its own copy
of the old key.

**A rebuild changes the host key.** Every deploy then fails at its
first ssh with `REMOTE HOST IDENTIFICATION HAS CHANGED`. That is the
check working: nothing trusts a new key until you do. After a
`terraform apply` that rebuilt a VM:

1. On the VM's console (Proxmox, not over the network), read its
   fingerprint:
   ```sh
   ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
   ```
2. From your workstation, scan the key and compare fingerprints. They
   must match step 1:
   ```sh
   ssh-keyscan -t ed25519 <host> > /tmp/k && ssh-keygen -lf /tmp/k
   ```
3. Set the variable to the scanned line, either the whole
   `ssh-keyscan` line or just `ssh-ed25519 AAAA…`:
   ```sh
   gh variable set CMDCTRL_DEV_HOST_KEY --body "$(cut -d' ' -f2- /tmp/k)"
   ```
4. Re-run the failed deploy (`gh run rerun <id> --failed`).

A variable that is unset, or not a parseable public key, fails the job
before any ssh ([ADR 0181](decisions/0181-deploy-credentials-fail-closed.md)).
There is no `accept-new` fallback any more.

### Secrets

| Where | Name | Notes |
|---|---|---|
| HomeLab | `CMD_AND_CTRL_ADMIN_TOKEN` | production |
| HomeLab | `CMD_AND_CTRL_DEV_ADMIN_TOKEN` | preview; Terraform rejects it if equal to production's |
| HomeLab | `CMD_AND_CTRL_TUNNEL_TOKEN` | production tunnel, made by hand |
| HomeLab | `CLOUDFLARE_API_TOKEN` | Tunnel:Edit + DNS:Edit, nothing broader |
| HomeLab | `CLOUDFLARE_ACCOUNT_ID`, `CLOUDFLARE_ZONE_ID` | |
| this repo | `CMDCTRL_HOST`, `CMDCTRL_DEV_HOST` | Actions **variables**, not secrets; CD fails the run if the one for the branch is unset, or if the two are equal |
| this repo | `CMDCTRL_PUBLIC_BASE_URL`, `CMDCTRL_DEV_PUBLIC_BASE_URL` | variables; default to the two fqdns |
| this repo | `CMDCTRL_DISCORD_REDIRECT_URI`, `CMDCTRL_DEV_DISCORD_REDIRECT_URI` | variables; no default — unset means sign-in stays off on that host |
| **environments `prod` and `dev`** | `CMDCTRL_DEPLOY_SSH_KEY` | environment secret, one per environment; the private key the deploy jobs (and, from `prod`, the Scryfall refresh) log in to the host as `krkn` with. Unset fails the job ([ADR 0181](decisions/0181-deploy-credentials-fail-closed.md)). See [Runners and credentials](#runners-and-credentials) |
| **environments `prod` and `dev`** | `CMDCTRL_DISCORD_CLIENT_ID`, `CMDCTRL_DISCORD_CLIENT_SECRET`, `CMDCTRL_GITHUB_TOKEN` | secrets; the same values in both environments, never at repository level, where any branch's workflow run could read them (#3335) |
| **environments `prod` and `dev`** | `CMDCTRL_GITHUB_APP_PRIVATE_KEY` (secret, the app's `.pem` pasted as is), `CMDCTRL_GITHUB_APP_ID` and `CMDCTRL_GITHUB_APP_INSTALLATION_ID` (variables) | the GitHub App that files in-app reports and deck requests as its bot (#3493). All three or none; with all three the server uses the app and ignores `CMDCTRL_GITHUB_TOKEN`. "Sync server env (GitHub App)" writes them, the key base64-encoded onto one line |
| **environment `prod`** | `CMDCTRL_DISCORD_BOT_TOKEN` | secret; **production only**, written to **both** `bot.env` (the gateway bot) and `/etc/cmd_and_ctrl/env` (the server's DM-invite route — see below). Unset skips the bot env sync with a notice; set turns a host that cannot run the bot into a CD warning (never a failure) |
| this repo | `CMDCTRL_DISCORD_APP_ID`, `CMDCTRL_DISCORD_GUILD_IDS` | variables; **production only**, written to `bot.env`. The app ID equals the sign-in client ID; guild IDs are comma-separated |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_ADMIN_USER_IDS` | variable; comma-separated Discord user snowflakes. The **server's admin allowlist** on **both** hosts ([ADR 0110](decisions/0110-remember-me.md) §3; a listed person is an admin only while they have admin mode on, [ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md) §2), written to `/etc/cmd_and_ctrl/env` on every deploy, **empty included**, by "Sync server env (admin allowlist)", which refuses a malformed value before writing it. On production it is also written to `bot.env`: who may run `/c2-end` (#614). An environment-level value overrides the repo-level one, so the two hosts can differ. Unset is supported: only the shared token is admin, and `/c2-end` refuses every caller rather than failing open |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID`, `CMDCTRL_DISCORD_PLAYER_ROLE_ID` | variables; Discord snowflakes. The **sign-up gate** on **both** hosts ([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md) §1): with both set, an account needs that role (Elder Dragon Highlander on the C2 server) in that server. Written to `/etc/cmd_and_ctrl/env` on every deploy, **empty included**, by "Sync server env (community)", which refuses one without the other or a malformed id before writing. Both unset is supported: the gate is off |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_INVITE_URL` | variable; the C2 Discord server's `https://discord.gg/…` invite, served by `GET /community`. Written by the same step, empty included; refused unless it is an `https` URL. Unset hides the client's Discord links |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_LFG_CHANNEL_ID`, `CMDCTRL_DISCORD_LFG_ROLE_ID` | variables; Discord snowflakes. The community server's #lfg channel and the role a new post pings ([ADR 0161](decisions/0161-an-lfg-board-in-discord.md) §7). Written by "Sync server env (community)", empty included; the channel needs the guild, the role needs the channel. Unset is supported: the board is off |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_RESULTS_CHANNEL_ID` | variable; a Discord snowflake. The community server's #game-results channel, where the bot posts a finished game's results for a table whose host opted in ([ADR 0174](decisions/0174-a-game-results-feed-in-discord.md) §6). Written by the same step, empty included; refused without the guild or unless it is a snowflake. The server also needs `CMDCTRL_DISCORD_BOT_TOKEN` (production only). Unset is supported: the feed is off and `GET /community` says `"results": false` |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_BUG_FORUM_ID` | variable; a Discord snowflake. The community server's bug-report forum channel: each in-app report filed as an issue (outside a table, or from a table posted to #lfg) also opens a thread there, closed when the issue closes ([ADR 0196](decisions/0196-bug-reports-mirrored-to-a-discord-forum.md) §1). Written by the same step, empty included; refused unless it is a snowflake; needs no guild. The server also needs `CMDCTRL_DISCORD_BOT_TOKEN` (production only) and a GitHub credential. Unset is supported: nothing is mirrored |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_DISCORD_MOD_LOG_CHANNEL_ID` | variable; a Discord snowflake. The private #mod-log channel: the server posts player reports and admin actions there, and the bot adds its approve/decline lines ([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md) amendment 2026-10-16). Written to the server by the community step and to `bot.env` by "Sync bot env", empty included; refused unless it is a snowflake; needs no guild. The server also needs `CMDCTRL_DISCORD_BOT_TOKEN` (production only). Unset is supported: nothing is posted |
| this repo, or **environment `prod`** | `CMDCTRL_DISCORD_ACCESS_REQUEST_CHANNEL_ID` | variable; a Discord snowflake. The #account-requests channel where the bot posts an access request with Approve and Decline buttons. Written to `bot.env` by "Sync bot env" (production only), empty included; refused unless it is a snowflake, or when `CMDCTRL_DISCORD_PLAYER_ROLE_ID` is unset. Unset is supported: no requests are posted |
| this repo, or **environment `prod`** | `CMDCTRL_DISCORD_PLAYER_ROLE_ID` (bot) | variable, the same one the community step writes for the server's sign-up gate: the role Approve grants. "Sync bot env" also writes it to `bot.env` (production only), empty included |
| this repo, or **environment `prod`** | `CMDCTRL_DISCORD_PRESENCE` (server and bot) | variable. Discord status ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md) §7, slice 6): `1` lets a person show their Discord status to their friends, read by the bot. It needs the privileged **Presence Intent** switched on in the Developer Portal first, and `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID`. "Sync server env (community)" writes it for the server and "Sync bot env" for the bot (production only), empty included; both refuse a value other than empty, `0` or `1`, and the bot step refuses `1` without the guild. Unset is supported and the default: off |
| this repo, or **environment `prod`** | `CMDCTRL_DISCORD_BAN_SYNC`, `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID` (bot) | variables. Ban sync ([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md) amendment 2026-10-29): `1` ends a person's sessions when the C2 server bans them, takes the player role away or sees them leave. It needs the privileged **Server Members intent** switched on in the Developer Portal first. The guild is the same variable the community step writes for the server. "Sync bot env" writes both to `bot.env` (production only), empty included; it refuses a flag other than empty, `0` or `1`, a malformed guild, or `1` without the guild and the player role. Unset is supported and the default: off |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_SHOP_TCGPLAYER`, `CMDCTRL_SHOP_CARDKINGDOM` | variables; optional shop links ([ADR 0179](decisions/0179-shop-links-for-real-cards.md)), one URL template per retailer holding `{url}` exactly once: an `https` wrapper with `{url}` after the host (`https://partner.example/c/123?u={url}`), or `{url}` first plus `&name=value` pairs (`{url}&partner=cmdctrl`). Served by `GET /config` as `"shops"`. Written to `/etc/cmd_and_ctrl/env` on every deploy, **empty included**, by "Sync server env (shop links)", which refuses a malformed template before writing (the server would refuse to boot on it). Set each per environment: a dev value only shows links on the preview. **Unset is the default: no shop links anywhere** |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_SUPPORT_KOFI`, `CMDCTRL_SUPPORT_PATREON` | variables; optional supporter links for the funding page ([ADR 0179](decisions/0179-shop-links-for-real-cards.md) "Supporter links"), each an `https` URL on that service's own domain (`https://ko-fi.com/yourname`, `https://www.patreon.com/yourname`). Served by `GET /config` as `"support"`. Written to `/etc/cmd_and_ctrl/env` on every deploy, **empty included**, by "Sync server env (support links)", which refuses a malformed value before writing (the server would refuse to boot on it). Set each per environment. **Unset is the default: the link is not shown** |
| this repo | `CMDCTRL_DISCORD_ADMIN_ROLE_IDS` | variable; **production only**, bot-only, written to `bot.env` on every deploy, empty included. Comma-separated role snowflakes — who may run `/c2-end` (#614) |
| this repo | `CMDCTRL_DISCORD_CARD_CHANNEL_IDS` | variable; **production only**, bot-only, written to `bot.env` on every deploy, empty included. Comma-separated channel snowflakes where the bot answers `[[Card Name]]` (#3324). Empty keeps the watcher off. Needs the Message Content intent switched on in the Developer Portal first |
| this repo, **environments `prod` and `dev`** | `CMDCTRL_R2_REPOSITORY` | environment variable, set in each; the restic repository URL for that host's bucket, `s3:https://<account_id>.r2.cloudflarestorage.com/<bucket>`. See [Backups](#backups) |
| this repo, **environments `prod` and `dev`** | `CMDCTRL_R2_ACCESS_KEY_ID`, `CMDCTRL_R2_SECRET_ACCESS_KEY` | environment secrets, set in each; an R2 API token scoped to that host's bucket. Written to `backup.env` |
| this repo, **environments `prod` and `dev`** | `CMDCTRL_RESTIC_PASSWORD` | environment secret, set in each; that host's restic repository key. **Never change it once the repository exists**, and keep a copy in the password manager: it is the only way to read a backup if GitHub's copy is lost, since secrets are write-only |
| this repo, or **environments `prod` and `dev`** | `CMDCTRL_MONITORING_URL` | variable; the monitoring VM's fixed address, scheme and host only (`http://192.168.200.40`: no port, no path, no trailing slash). One VM serves both hosts, so a repo-level value is enough. See [Monitoring agent](#monitoring-agent) |
| this repo, **environments `prod` and `dev`** | `CMDCTRL_MONITORING_PUSH_PASSWORD` | environment secret, set in each; that host's push credential on the monitoring VM (its hash is a HomeLab tfvar). Written to `/etc/alloy/env`. Unset or `REPLACE_ME`: Alloy is stopped, with a warning |
| **environment `prod`** | `CMDCTRL_DISCORD_RELEASE_WEBHOOK` | secret; a Discord webhook URL for the #announcements channel. After a successful production deploy, the `release-notes` job posts the player-facing commit subjects since the previous `main` tip (chore, ci, test, build and style are left out). Unset skips the post. Create it in Discord under the channel's Integrations → Webhooks. Never echoed, and a failed post never fails a deploy |
| **environment `census`** | `CENSUS_DEPLOY_KEY` | environment secret; the `census-publish` job's own push credential, not `GITHUB_TOKEN`. The environment admits `develop` only (#3335). Until it holds the secret, the job falls back to a repository secret of the same name. See [Census publish deploy key](#census-publish-deploy-key) below for setup |

The preview's admin token is generated by Terraform and lands in
`/etc/cmd_and_ctrl/env` on the dev VM — the same path production uses
on its own VM. Read it with
`sudo grep CMDCTRL_ADMIN_TOKEN /etc/cmd_and_ctrl/env` on that host.

`CMDCTRL_SESSION_KEY`, the session signing key (#517,
[ADR 0044](decisions/0044-surviving-a-deploy.md) decision 3), is in
neither table because it lives nowhere but the host. CD's "Ensure server
env (session signing and identity keys)" step generates it on the VM the first time it
finds it missing, and leaves it alone after that. Each host has its own,
so a preview session does not validate on production. Rotating it logs
every player out: delete the line from `/etc/cmd_and_ctrl/env` and
redeploy.

`CMDCTRL_IDENTITY_KEY`, the key that encrypts Discord refresh tokens in
the database (S34 sub-PR 2, [ADR 0051](decisions/0051-user-database.md)
decision 5), is provisioned the same way by the same CD step, "Ensure
server env (session signing and identity keys)": generated on the host
the first time it is missing, never rewritten, one per host. It must be
at least 32 bytes and differ from both the admin token and the session
key, or the server refuses to boot. Without it, Discord sign-in still
works and the user row is still written, but the refresh token is
dropped and the boot log warns. Rotating it (delete the line, redeploy)
makes the stored refresh tokens unreadable; nothing reads them yet, and
no one is logged out.

`CMDCTRL_DISCORD_BOT_TOKEN` is the one Discord value **both** units
need. The gateway bot has always read it from `/etc/cmd_and_ctrl/bot.env`
(`root:cmdctrl-bot`, mode `0640`); since S34 sub-PR 6 the *server*
reads it too, from its own `/etc/cmd_and_ctrl/env`, for ADR 0051
decision 5's direct-message invites (`POST /games/{id}/invites/dm`,
[#613](https://github.com/krakenhavoc/cmd_and_ctrl/issues/613)). Two
files rather than one shared file, because the two units run as
different users off different `EnvironmentFile=`s and the server cannot
read the bot's copy. Both are written from the same Actions secret on
the same deploy — "Sync server env (Discord DM invites)" and "Sync bot
env" — so rotating the secret in the Developer Portal and re-running
main updates both.

**Production only**, like every other bot value: there is one Discord
application, and a preview box DMing real people from the same bot
identity is the double-send the bot's prod-only rule already exists to
prevent. The develop deployment therefore has no token, which is a
supported state and not a failure: the DM route answers `503` naming
the variable, every other route is unchanged, and the boot log says
which state the process is in, once. It never falls open. The route
also needs an origin to build the invite link against
(`CMDCTRL_PUBLIC_BASE_URL`, falling back to `CMDCTRL_CLIENT_BASE_URL`);
missing that is the same 503, for the same reason bug-report
attachments have no default origin — a wrong one produces a DM full of
dead links.

### Census publish deploy key

`CENSUS_DEPLOY_KEY` is what the `census-publish` job in `ci-cd.yml`
pushes the regenerated catalog census with, back to `develop`
(Discussion #1231, review points 2 and 3). It used to publish to
`main` as well. Since #3335 it does not: `main` is a merge of
`develop`, so its census is `develop`'s (the `main` runs checked for
#3335 ended "census block unchanged"), and that lets the `main` ruleset have
no bypass at all. It is a repository
deploy key rather than `GITHUB_TOKEN` or a ruleset bypass for the
GitHub Actions app, on purpose: a deploy key can be scoped to exactly
this repository and named individually as a bypass actor, where an
`always` bypass for the Actions app — the shape #1247 shipped — covers
every push this workflow makes, not just the one docs-only commit that
actually needs to bypass anything.

This is a one-time **admin** setup (the account that pushes day to day
has push access but not admin on this repository, so these four steps
are Luke's):

1. Generate a dedicated ed25519 key pair. Do not reuse a personal or
   host key:
   ```bash
   ssh-keygen -t ed25519 -C "cmd_and_ctrl census-publish" \
     -f census-publish-deploy-key -N ""
   ```
2. Add the **public** half (`census-publish-deploy-key.pub`) as a
   repository deploy key with write access: repo Settings → Deploy
   keys → Add deploy key → paste the contents → check "Allow write
   access".
3. Add the **private** half (the whole `census-publish-deploy-key`
   file, `-----BEGIN OPENSSH PRIVATE KEY-----` line through
   `-----END...-----`) as the secret `CENSUS_DEPLOY_KEY` of the
   **`census` environment**: Settings → Environments → `census` (create
   it if missing, with "Deployment branches and tags" set to
   "Selected branches and tags" and the single rule `develop`) → Add
   environment secret. Not a repository secret: any workflow run on any
   branch of this repository can read one of those, and this key
   bypasses the `develop` ruleset.
   Delete the local copy of both files afterwards — like the restic
   password above, GitHub secrets are write-only, so there is no way
   to read this back later; regenerate and replace it if it is lost.
4. On the **`develop`** ruleset only (Settings → Rules → Rulesets),
   add **Deploy keys** as a bypass actor, mode "Always". This names
   deploy keys as a class of actor, not this specific key, so it
   authorizes exactly the credential `census-publish` holds and
   nothing else in this workflow — the narrower scope Luke's review
   asked for in place of the app-wide bypass #1247 shipped with. The
   **`main`** ruleset has no bypass actor: nothing reaches `main` but
   a reviewed merge (#3335). Keep this the only deploy key with write
   access, since any other one would get the same bypass.

**Rotation:** repeat steps 1-3 with a new key pair, then remove the
old public key from Settings → Deploy keys. Step 4 does not need to
change — it names the actor type, not a specific key.

**Why a census commit starts no run.** `ci-cd.yml`'s `push` trigger has a
`paths-ignore` naming the two generated files, so a push that changes only
those (which is exactly what `census-publish` pushes) starts no run: no
tests, and no redeploy of dev or prod. The commit message carries no
skip-CI marker. GitHub applies that marker to pull-request runs too, on any
PR whose head is the marked commit. The develop → main promotion PR's head
is develop's tip, so every promotion opened just after a census publish got
no checks and could not merge (#1810).

## Code scanning

`.github/workflows/codeql.yml` runs CodeQL's default query suite over the
workflows, the Go server, the client and the Python scripts. It runs on every
push to `main`, on every PR into `main` and weekly (Saturdays 03:17 UTC). It
isn't a required check. Alerts are on the repository's **Security** tab.

A newer push to a PR cancels that PR's outdated scan. Scans of `main` and the
weekly one are never cancelled and never replaced while they wait.

**A Go scan takes minutes or hours.** A full one took 97 to 173 minutes in
December 2026. For each file, CodeQL's Go extractor writes out every type the
file can reach, and nearly every card file reaches most of the engine's. A
66-line card produced 354,237 lines, and there are about 42,000 files. The time
grows with the number of files, and nothing in the workflow shortens it without
leaving code out of the scan.

A PR scan is quick (4 to 7 minutes) when it can build on the database saved by
`main`'s last scan. It falls back to a full scan when the PR changes 300 files
or more, because GitHub's API lists at most 300. A promotion of fewer than 300
files avoids that.

### Switching from default setup

Until the switch, GitHub's default setup does the scanning. While it is on,
GitHub rejects the results the workflow uploads, so it must be turned off, and
only the owner can do that. Do it after the first promotion that carries
`codeql.yml` has merged. It isn't urgent: until then default setup keeps
scanning `main`, and only the workflow's uploads fail.

1. Merge the promotion as usual. Default setup still scans the PR and `main`.
   The workflow's own `Analyze (…)` checks fail when they upload, which is
   expected and doesn't block the merge.
2. After the merge, wait for the **cmd_and_ctrl CodeQL** run on `main`'s latest
   commit to finish. Go fails last, after about two hours.
3. Open Settings → Advanced Security. Next to **CodeQL analysis**, open the
   **⋯** menu and choose **Disable CodeQL**.
4. On that same run, choose **Re-run jobs** → **Re-run failed jobs**. If
   `main` has moved on since, use the run for its newest commit.
5. Check that all four jobs are green. If one failed, turn default setup back
   on in the same place. GitHub then disables the workflow, so enable it again
   on the Actions tab before a second try.
6. Once all four are green, remove default setup's old results: Security → Code
   scanning → **Tool status** → CodeQL, select the default setup configuration,
   then **⋯** → **Delete configuration**. Left in place, its alerts stay open
   even after the code is fixed.

**No new scan of `main` completes between step 3 and the end of step 4**: a few
minutes for three of the languages and about two hours for Go. Existing alerts
stay visible throughout.

The re-run in step 4 has not been tried. If it doesn't upload, the next push to
`main` or the weekly scan starts a fresh run; turn default setup back on if
neither is near.

## Runners and credentials

What can reach the hosts, and from where (#3335).

**Runners.** The self-hosted runners exist for the jobs that must reach
the LAN: `cmdctrl-cd-dev`, `cmdctrl-cd-prod` and
`scryfall-refresh.yml`. Every test job, nightly ones included, runs on
GitHub-hosted runners, so no `npm ci`, Playwright install or test
binary runs where a deploy credential is. Keep it that way: a new job
that wants a self-hosted runner and is not a deploy is a design
question, not a `runs-on` line.

The deploy jobs run only on the runners labelled `deploy`
(`runs-on: [self-hosted, deploy]`, written into each job). Today that
is `gunner-0` and `gunner-1`. To add or swap a deploy runner, give it
the label (Settings → Actions → Runners → the runner → Labels) before
taking the label off the old one; with no runner labelled `deploy`,
every deploy queues. The label used to come from the repository
variable `CMDCTRL_DEPLOY_RUNNER_LABEL`, and unset meant any self-hosted
runner. That fallback is gone
([ADR 0181](decisions/0181-deploy-credentials-fail-closed.md)) and the
variable is unused.

Any new job that must reach the hosts (a rollback, a backup check) is
a deploy job and follows the same three rules: `runs-on:
[self-hosted, deploy]`, `environment: dev` or `prod`, and
`scripts/pin-host-key.sh` then `scripts/load-deploy-key.sh` before its
first ssh, with the key removed in an `if: always()` last step.

Two settings still send test jobs to self-hosted runners: making the
repository private (the `github.event.repository.private` fallback)
and setting `CI_RUNNER` to `self-hosted`. Either would put dependency
code on whichever self-hosted runner takes the job, a deploy runner
included if the runners share a host or a user. Do neither without
first giving test jobs runners of their own, on a machine or user that
holds no deploy key.

**Actions.** Every workflow uses only GitHub's own actions (`actions/*`
and `github/codeql-action`), and the repository allows no others (Settings → Actions → General). Each
`uses:` is pinned to a full commit SHA, with its release tag in a
trailing comment (`actions/checkout@<sha> # v7.0.1`), so a moved tag
cannot change what runs in a job that holds a deploy key. Dependabot
(`.github/dependabot.yml`) opens one grouped PR into `develop` a week
that bumps the SHAs and their comments. Pin a new `uses:` line the
same way, with the SHA from `gh api repos/<owner>/<repo>/commits/<tag> -q .sha`.

**Credentials.**

| Credential | Where it lives | Who can read it |
|---|---|---|
| SSH key for `krkn` on each host | environment secret `CMDCTRL_DEPLOY_SSH_KEY` in `dev` and `prod`; each host's `authorized_keys` holds only its own environment's key and the owner's | a job that names the environment, on that environment's branch: `develop` for `dev`, `main` for `prod` |
| Host public keys | variables `CMDCTRL_HOST_KEY`, `CMDCTRL_DEV_HOST_KEY` | public; see [SSH host keys](#ssh-host-keys) |
| Server and bot secrets | `prod` and `dev` environment secrets only; the repository-level copies were deleted on 2026-10-14 | as above. Never add one back at repository level: a repository secret is readable by any same-repository run, on any branch |
| Census deploy key | environment secret `CENSUS_DEPLOY_KEY` in `census` | `census-publish`, on `develop` |
| Alert webhook | repository secret `CMDCTRL_ALERT_DISCORD_WEBHOOK` | any same-repository run. `uptime.yml` runs every 10 minutes and on pull requests, so it has no environment and the secret stays here; it can only post to the one Discord channel. `ci-cd.yml`'s `deploy-alert` job also posts here when a dev or prod deploy fails (#3326) |
| Release webhook | environment secret `CMDCTRL_DISCORD_RELEASE_WEBHOOK` in `prod` | the `release-notes` job, on `main` only. Posts to #announcements, not the ops channel |

`krkn` has broad `sudo` on both hosts, so its SSH key is root on both.
Making `${DEPLOY_ROOT}/scripts` root-owned would not change that while
the grant is broad, and CD cannot do it alone: whatever installs the
scripts as root needs that same `sudo`. The fix is on the host side, in
the HomeLab template: a sudoers grant narrowed to the exact commands CD
runs, and the scripts it runs as root installed root-owned, outside
`krkn`'s reach. Until then, the protection is that the key exists only
inside a deploy job.

**Rotation runbook (outline).** Where each value lives and what picks
up a new one. None needs a code change.

- **Deploy SSH key** (`CMDCTRL_DEPLOY_SSH_KEY`): `ssh-keygen -t ed25519 -N ""`,
  one pair per host. Add the public half to `krkn`'s `authorized_keys`
  through the HomeLab template and apply, set the private half as that
  environment's secret, and re-run a deploy. Remove the old public key
  once a deploy with the new one is green.
- **Admin token** (`CMDCTRL_ADMIN_TOKEN`): a HomeLab Terraform secret per
  host, written into `/etc/cmd_and_ctrl/env` by cloud-init. Change the
  tfvar, apply, restart the service. The next production deploy copies
  it into `bot.env`. Every admin-token session ends.
- **Discord bot token** (`CMDCTRL_DISCORD_BOT_TOKEN`): reset it in the
  Developer Portal, update the secret, re-run the latest `main` deploy.
  It rewrites both `bot.env` and the server's env file.
- **Discord OAuth client secret** (`CMDCTRL_DISCORD_CLIENT_SECRET`):
  reset it in the Developer Portal, update the secret (in both
  environments), re-run a deploy of each branch. Sign-in fails on a
  host until its deploy has run.
- **GitHub App key** (`CMDCTRL_GITHUB_APP_PRIVATE_KEY`): generate a new
  private key on the app's settings page, update the secret (in both
  environments), re-run a deploy of each branch, then delete the old key
  on GitHub. Installation tokens are minted per hour, so nothing else
  needs rotating.
- **GitHub PAT** (`CMDCTRL_GITHUB_TOKEN`, the fallback before the app):
  create a new fine-grained token (Issues: write, this repository only),
  update the secret, re-run a deploy of each branch, then revoke the old
  token. Once the app is set up, delete the secret and revoke the token.
- **Session and identity keys** (`CMDCTRL_SESSION_KEY`,
  `CMDCTRL_IDENTITY_KEY`): live only on the host. Delete the line from
  `/etc/cmd_and_ctrl/env` and redeploy; CD generates a new one. A new
  session key logs everyone out. A new identity key makes the stored
  Discord refresh tokens unreadable and logs nobody out
  ([Secrets](#secrets)).
- **Census deploy key** (`CENSUS_DEPLOY_KEY`): see
  [Census publish deploy key](#census-publish-deploy-key).

## Capacity

Measured on production on 2026-10-11, with the owner's go-ahead and nobody
playing. The raw numbers, the timeline and the run's log summary are on
[#2978](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2978).

**The host:** prod is 2 vCPU and 4 GB RAM (HomeLab
`env/prd/terraform.tfvars`). The server idles at about 1.25 GB, most of it
the Scryfall card index, and each table adds about 40 MB (measured locally).

**The load:** tables of four heuristic bots on the curated decks, each with
three spectator sockets standing in for connected players, ramped through
the public URL behind Cloudflare.

| Tables | healthz p50 | healthz p95 (max) | Frames/s per table |
|---|---|---|---|
| 0 | 31 ms | 56 ms | — |
| 10 | 37 ms | 69 ms | 4.20 |
| 20 | 42 ms | 155 ms | 3.97 |
| 30 | 94 ms | 332 ms | 3.63 |

**The ceiling is about 30 four-bot tables.**
- CPU saturates first: by 30 tables the bots were slowing down and latency had tripled.
- Memory then tipped it over. Between 31 and 36 tables new tables timed out and the server stopped answering for about 2.5 minutes, then the process died.
- It took about 7 minutes to come back, between the card index load and the restore pass.
- On boot it restored 29 of the 36 tables that had killed it. With no cap that is a crash loop, which [#2977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2977) fixes.
- Six tables were left as `active` rows the lobby no longer knew ([#2987](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2987)).

**The owner's decision (2026-10-11):** don't grow the VM yet. A soft cap of
about 30 games, or about 120 players, is enough for a hobby project. Human
tables have no bots, so they cost less CPU than the bot tables measured
here.

**Checked again on 2026-12-27, locally** (#8900). A server held to 2 CPUs,
17 four-bot tables with three spectators each, and four people at one more
table: load 176 of 180. A move is timed from sending it until all four
people have the new view.

| | Move p50 | Move p95 | CPU, of 2 | Memory |
|---|---|---|---|---|
| No bot tables | 12 ms | 14-16 ms | 0.1 | 1.6-1.9 GB |
| At the cap, 17 minutes | 11-15 ms | 30-151 ms | 0.7-0.9 | 2.4-3.2 GB |
| All 17 left to their bots, playing out fast at once | 355-498 ms | 1.0-1.1 s | 1.9 | 3.5 GB |
| The same, one playing out at a time (now) | 11-15 ms | 38-140 ms | 0.8-1.3 | 2.5-3.3 GB |

- The cap holds at the bots' normal pace. The first test's two-minute steps ended before the sweep's first tick at five minutes, which is when a game left to its bots speeds up, so it never saw the third row.
- At both caps a newcomer gets the `server_full` answer, a seated player can still reconnect, and a deleted table's room is free at once.
- A finished table keeps about 1.2 MB of memory until the next restart, and its bots stop.
- Memory is this machine's, with a card file of one printing per card. It is not a figure for production (#7516).

**Re-running it.** The harness is `scripts/loadtest.mjs` (Node 22, no
dependencies).
- Point it at the dev preview first. Run it against production only with the owner's say-so and nobody playing.
- Pass the admin token as `env:VAR` or as a file you delete afterwards. It is never printed.
- Example: `node scripts/loadtest.mjs https://cmd-dev.labxp.io env:CMDCTRL_ADMIN_TOKEN --steps 10,20,30 --step-secs 120`
- Stop early by creating `loadtest.STOP`, or press Ctrl-C.
- Use steps longer than five minutes (`--step-secs 420`), so the idle sweep runs during the test.
- It stops by itself at the first sign of a ceiling: healthz p95 over 2 s, more than 5% errors, three failed creates in a row, or stalled tables.
- Its cleanup deletes every `loadtest-*` table, waiting for a crashed server to come back first.
- Watch Grafana's Server and Hosts dashboards while it runs. The harness only sees the client side.

### Idle tables close on their own

Nobody archives abandoned tables by hand any more ([ADR 0211](decisions/0211-closing-idle-tables.md),
#4562; this replaces §8's daily hand-archiving). The sweep
([docs/lobby.md](lobby.md), "Idle tables are closed") closes an unstarted
table after 24 hours with no activity, a started game after 48 hours with
no move by a person (the players see a notice over the dock, and those
with "Your turn" DMs get one DM, 12 hours before), and a game left to its
bots with nobody at the table after an hour, having played it out at the
fast pace first, one such game at a time. What to do when:

- **Someone asks for a closed table back.** `/admin/games`, filter
  archived: the row's outcome says why it closed and the table page shows
  its last activity. **Unarchive** within 48 hours of the close gives it a
  fresh clock. After 48 hours the room and its restore point are gone
  (the row reads ended, and the replay is kept); it cannot be resumed.
- **Is it working?** The Overview's Capacity row: tables closed by kind
  (`cmdctrl_capacity_idle_closed_total`), and the warnings and unloads
  beside it. Each close logs `idle table closed` at INFO with the game and
  the reason. No alert: a close is the system working.
- **Turn a cleanup off.** Set `CMDCTRL_IDLE_LOBBY_TABLE_AFTER`,
  `CMDCTRL_IDLE_GAME_AFTER` or `CMDCTRL_IDLE_BOTS_AFTER` to `0` as a
  repository or environment variable and deploy ([docs/env.md](env.md)).
  `0` for the bots also stops the fast play-out.

## Dev-only features

Enabled only when `CMDCTRL_ENV=dev`. Each may be individually turned
**off** on the preview to rehearse production behaviour; none can be
turned **on** in production.

| Feature | Variable |
|---|---|
| Raw protocol frame inspector | `CMDCTRL_DEV_FRAME_INSPECTOR` |
| Card spawn | `CMDCTRL_DEV_CARD_SPAWN` |
| Drive all seats from one browser | `CMDCTRL_DEV_SEAT_SWAP` |
| Replay scrubber | `CMDCTRL_DEV_REPLAY_SCRUBBER` |

The Planechase table option was a dev feature until 2026-12-24 and is now
offered on every deployment ([ADR 0216](decisions/0216-planechase-as-a-table-option.md),
owner answer 3, amended). It has no variable. `GET /config` still lists
`features.planechase`, always `true`, so an older client draws the option.

`GET /config` reports the live answer:

```console
$ curl -s https://cmd-dev.labxp.io/config
{"env":"dev","features":{"card_spawn":true,"seat_swap":true,"frame_inspector":true,"replay_scrubber":true,"planechase":true},"shops":[],"support":{}}
$ curl -s https://cmd.labxp.io/config
{"env":"prod","features":{"card_spawn":false,"seat_swap":false,"frame_inspector":false,"replay_scrubber":false,"planechase":true},"shops":[],"support":{}}
```

`shops` is not a dev feature: it lists the shop link templates set by
`CMDCTRL_SHOP_*` ([ADR 0179](decisions/0179-shop-links-for-real-cards.md)),
`[]` when none is set, on either host. `support` lists the optional
Ko-fi and Patreon links set by `CMDCTRL_SUPPORT_KOFI` and
`CMDCTRL_SUPPORT_PATREON` (#3558): `{}` when neither is set, otherwise
`{"kofi":"https://ko-fi.com/…","patreon":"https://www.patreon.com/…"}`
with an unset link left out.

### Card spawner

The **SPAWN** tab in the dev dock. Search by name, pick a seat and a
zone, spawn.

- Spawned cards go through `deck.ToGameCard`, the same conversion the
  deck importer uses, so they carry a real OracleID and the effect
  catalog matches them. A spawned Blood Artist actually watches for
  deaths.
- **Battlefield spawns fire ETB triggers**, so a spawn can put things
  on the stack. That is the point, but the resulting snapshot may
  differ by more than the cards you asked for.
- The game must be **active**; the stack is refused (spawn to hand and
  cast it); count is capped at 20.
- Spawns route through the room like every other mutation, so they land
  in the replay.

Life, counters, poison, energy and phase are **not** here — an admin
session can already set those on any seat through the ordinary action
protocol.

### Seat swap

The **SEAT** dropdown. Admin sessions only. It adds no server
capability: an admin could always bind to any seat with `?player=` on
the WebSocket URL. Two surprises:

- **Binding to a seat gives up the admin bypass.** Player-scoped gates
  now apply to you as that seat. Switch to *— spectate —* for the
  moderator override.
- **Switching reconnects.** A brief blank frame is expected.

### Replay scrubber

The **REPLAY** tab loads this game's recorded snapshots and steps the
board through them. No re-simulation — every frame is exactly what the
server recorded.

- **Frames are unfiltered**: a replay shows every hand.
- **Scrubbing hides the quick-action toolbar**, which would otherwise
  mutate the live game while you look at the past.
- "reload" picks up frames added since you loaded. A download taken
  mid-write can end in a half-written line; the parser drops it and
  keeps everything before.

Seeded shuffles were scoped alongside this and dropped — the spawner
reaches a chosen board state directly. Say so if you want them.

**Adding a dev feature.** Add the field to `appenv.Features`, register
its variable in `featureVars`, mirror the JSON key in
`client/src/lib/env.ts`, wrap every route in `requireDev` /
`requireDevFeature` **outside** `auth.Middleware`, and add the path to
**both** `client/vite.config.ts` and the `@api` matcher in
[`deploy/Caddyfile`](../deploy/Caddyfile). A route missing from either
fails silently: the client gets `index.html`, fails to parse it, and
hides the feature.

`deploy/Caddyfile` lives in this repo, not in the HomeLab template: the
CD job validates it and installs it on both hosts on every deploy, so
the route and its proxy entry belong in the same pull request. That is
the whole reason it moved — while it lived in cloud-init, nobody
editing routes ever opened it.

## Client addresses behind the tunnel

A request reaches the server as Cloudflare edge → cloudflared on the VM
(ingress `http://localhost:80`) → Caddy `:80` → `127.0.0.1:8080`, so its
socket address is always loopback. With `CMDCTRL_TRUST_FORWARDED=1`,
which CD sets on both hosts, `server/internal/util/clientip` names the
client from `CF-Connecting-IP` (Cloudflare overwrites it at the edge),
then from the rightmost non-loopback `X-Forwarded-For` entry. Every
per-IP rate limiter keys on that, and the WebSocket logs record it as
`remote`. `deploy/Caddyfile` trusts loopback (`trusted_proxies`) so Caddy
appends to Cloudflare's `X-Forwarded-For` instead of replacing it with
`127.0.0.1` (#3334).

This is only sound while the origin is reachable through the tunnel
alone: anything that can reach Caddy or `:8080` directly can send those
headers with any value and pick its own rate-limit bucket.

To check it on a host, two visitors on different networks hitting the
same limited route must not share a 429, and the `remote` on a
WebSocket log line (`journalctl -u cmd-and-ctrl | grep remote`) must be
a public address, not `127.0.0.1`.

## Discord

Add `https://cmd-dev.labxp.io/auth/discord/callback` to the existing
application's redirect URIs. Same client ID and secret.

**Do not run the bot on dev.** Two processes logged into the same
application both answer every slash command. CD enforces this
(`if: env.IS_DEV != 'true'` on every bot step: binary, unit, `bot.env`
and restart) — do not work around it by installing the bot unit on the
preview by hand.

Each allowed guild authorizes the app with the `bot applications.commands`
scopes and no permissions (decided 2026-09-16, ADR 0004): the bot user has
to be a guild member to send DM invites (#613). A guild authorized before
then needs re-authorizing once. The install URL is in
[deploy/README.md](../deploy/README.md#discord-scopes).

## Uptime watcher

`.github/workflows/uptime.yml` (logic in `scripts/uptime-watch.sh`) is the
off-node check, and it watches the monitoring VM, not the sites. Cloudflare's
Bot Fight Mode challenges GitHub runners with a 403 and no WAF rule can skip
it, so a runner cannot curl `/healthz`. Instead the VM sends a **heartbeat**:
the HomeLab monitoring VM writes the repo Actions variable
`CMDCTRL_MONITORING_HEARTBEAT` (Unix epoch seconds) every 5 minutes, but only
while its Prometheus and Alertmanager are ready. Every 10 minutes a
GitHub-hosted runner reads it. This is the check for the failure nothing on
the VM can report: the Proxmox node, the house's internet or the monitoring
stack is down
([ADR 0123](decisions/0123-monitoring-metrics-logs-dashboards-and-alerts.md) §8,
#598 item 3). While the VM is up, its own alerts (`SiteDown`,
`ServerNotReporting`) cover the sites.

- **Stale** means older than 1200 s (20 minutes).
- **The state is one issue**, titled `` `monitoring` heartbeat lost `` with
  the label `outage`. The first stale run opens it and posts once to
  Discord. While it stays open, nothing more is posted. The first fresh run
  comments the gap, closes the issue and posts the recovery. The workflow
  creates the `outage` label itself if it is missing.
- **Not configured is not an outage.** A variable that is unset, empty or not
  a number logs `::warning::heartbeat not configured` and does nothing else.
  A heartbeat more than 5 minutes in the future (the VM's clock is ahead)
  warns and counts as fresh.
- **The secret** is the Actions secret `CMDCTRL_ALERT_DISCORD_WEBHOOK`, a
  Discord webhook URL (it can be the channel Alertmanager uses). Unset, the
  run logs a warning and still opens and closes the issue.
- **The writer's token lives on the HomeLab side.** The owner creates a
  fine-grained personal access token on this repo with the permission
  "Variables: Read and write" and stores it in HomeLab's Bitwarden. Nothing in
  this repo holds it.
- **Schedules run only from `main`**, so the watcher starts with the
  promotion that carries it, and GitHub may run a tick several minutes late
  or skip it under load. Fine for an outage measured in hours.
- **Dry run.** A pull request that touches the workflow runs it as a dry
  run, and once it is on `main`, `gh workflow run uptime.yml -f dry_run=true`
  does the same: it reads the heartbeat and prints whether it would open or
  close the issue and what it would post, changing nothing. A dispatch with
  `dry_run=false` is live.

## Monitoring agent

Each host runs [Grafana Alloy](https://grafana.com/docs/alloy/), which
pushes metrics and logs to the monitoring VM in HomeLab
([ADR 0123](decisions/0123-monitoring-metrics-logs-dashboards-and-alerts.md)
§1, §4, §5, §10). Alloy pushes, so the hosts open no new inbound port.
The dashboards, the alerts and what to do when each fires are in
[monitoring.md](monitoring.md).

| Piece | Where |
|---|---|
| Config | [`deploy/alloy/config.alloy`](../deploy/alloy/config.alloy), installed as `/etc/alloy/config.alloy` |
| Unit drop-in | [`deploy/alloy/cmdctrl.conf`](../deploy/alloy/cmdctrl.conf), installed as `/etc/systemd/system/alloy.service.d/cmdctrl.conf`: adds `EnvironmentFile=/etc/alloy/env` and the `systemd-journal` group. The package's own unit and `/etc/default/alloy` are left as shipped |
| Credentials | `/etc/alloy/env`, `root:alloy 0640`, rewritten by CD on every deploy: the monitoring URL, this host's push password, the `env` label, and `CUSTOM_ARGS` (UI on `127.0.0.1:12345`, usage reporting off) |
| Installer | [`scripts/ensure-monitoring-agent.sh`](../scripts/ensure-monitoring-agent.sh), run as root by the CD step "Ensure monitoring agent" |
| Textfile directory | `/var/lib/cmdctrl-metrics`, `root:cmdctrl 0775`. Other jobs drop `*.prom` files here for Alloy to read |
| Server metrics | `CMDCTRL_METRICS_ADDR=127.0.0.1:9464`, set on both hosts by "Sync server env (metrics listener)", before the restart |

**What it ships.** Every series and stream carries `env` (`prod` or
`dev`) and `host` (the VM's hostname).

- **The server's metrics:** `127.0.0.1:9464/metrics`, scraped every
  30 s as job `cmdctrl-server`.
- **Host metrics:** Alloy's built-in node exporter, job `node`, every
  30 s. Collectors: cpu, meminfo, loadavg, stat, filesystem, diskstats,
  netdev, systemd and textfile. The systemd collector covers the
  `cmd-and-ctrl*`, `caddy`, `cloudflared` and `alloy` units and timers.
- **The off-site backup's outcome:** `scripts/backup-offsite.sh`
  writes `/var/lib/cmdctrl-metrics/backup.prom` at the end of every run
  (`cmdctrl_offsite_backup_last_exit_code`, and
  `cmdctrl_offsite_backup_last_success_timestamp_seconds`, carried over
  from the last good run when a run fails). The textfile collector reads
  it. The backup unit may write to that directory and nothing else
  outside its cache (`ReadWritePaths=`).
- **Logs:** the journal of `cmd-and-ctrl`, `cmd-and-ctrl-bot`,
  `cmd-and-ctrl-backup`, `caddy` and `cloudflared`, plus what systemd
  itself logs about those units ("Main process exited", "Start request
  repeated too quickly"). Stream labels are `unit` and `level` only;
  `level` is read from a JSON line's `level`, lower-cased, and left off
  a line that is not JSON or names no known level. `game_id`,
  `user_id`, `player` and `remote` stay in the line, searchable in Loki
  with `| json`, and never become labels.

**Pushed to** `${CMDCTRL_MONITORING_URL}:9091/api/v1/write` (Prometheus
remote write) and `${CMDCTRL_MONITORING_URL}:3101/loki/api/v1/push`
(Loki), with basic auth: the username is the environment (`prod` or
`dev`), the password is that environment's
`CMDCTRL_MONITORING_PUSH_PASSWORD`.

**Inputs.** The Actions variable `CMDCTRL_MONITORING_URL` and the
environment secret `CMDCTRL_MONITORING_PUSH_PASSWORD`, in `prod` and in
`dev` (see [Secrets](#secrets)). Set them with:

```sh
gh variable set CMDCTRL_MONITORING_URL --body "http://<monitoring VM address>"
gh secret set CMDCTRL_MONITORING_PUSH_PASSWORD --env prod   # prompts; the prod push credential
gh secret set CMDCTRL_MONITORING_PUSH_PASSWORD --env dev    # the dev one
```

Then deploy with a new push, not a rerun (a rerun reuses the old run's
values).

**Missing values never fail a deploy.** If either is unset or still
holds `REPLACE_ME`, the step names it in a `::warning::`, stops and
disables Alloy, and the deploy stays green. The game does not depend on
its monitor. `CMDCTRL_METRICS_ADDR` and the textfile directory are set
up either way: a loopback listener nobody scrapes costs nothing.
Malformed values are different. A URL with a port, path or trailing
slash, or a password with a `'` or a newline, fails the step, and so do
a failed apt install, a Grafana apt key whose fingerprint is not the
pinned one, and a config that `alloy validate` refuses. The step runs
last, after the game is deployed and verified, so none of these can
leave a half-deployed server. Alloy not ready 20 s after its restart,
or a server that does not answer on `127.0.0.1:9464`, is a warning.

**Versions.** The script pins Alloy (`ALLOY_VERSION`, now `1.20.1-1`)
and holds the package, so `apt upgrade` never moves it. To move it,
change the pin, check `deploy/alloy/config.alloy` with that version's
`alloy validate`, and deploy. The package is large (about 165 MB to
download, 550 MB installed) but is downloaded only when the pin changes.
Alloy restarts only when the package, the config, the env file or the
drop-in changed, and is started if it was stopped.

**Checking on it** (on the host):

```sh
systemctl status alloy --no-pager                        # active (running)
journalctl -u alloy -n 50 --no-pager                     # push errors name the endpoint and the HTTP status
curl -s 127.0.0.1:9464/metrics | head                    # the server's own metrics
cat /var/lib/cmdctrl-metrics/backup.prom                 # after the first backup run
curl -s 127.0.0.1:12345/-/ready                          # Alloy is ready
```

Alloy's UI shows each component's health and what it is sending. It
listens on loopback only, so tunnel to it:

```sh
ssh -L 12345:127.0.0.1:12345 krkn@<host>    # then open http://127.0.0.1:12345
```

A `401` in Alloy's log means the push password does not match the hash
the monitoring VM holds for that env. A refused connection means the
monitoring VM is down or its firewall refuses this host. Metrics wait
in Alloy's write-ahead log and catch up when it returns; log lines are
retried for a few minutes and then dropped from Loki, though the host's
journal still has them.

## Operating notes

**Which environment am I looking at?** The client shows a fixed `DEV`
badge in the bottom-right on the preview and nothing on production.
`curl -s <host>/config` is the authoritative answer.

**Logs.** `journalctl -u cmd-and-ctrl -f` on either host — same unit
name. The server logs a boot line naming its environment and, on dev, a
WARN listing the enabled features. If the journal and the browser badge
disagree, the browser is talking to a different backend than you think.

**Restarts and the start limit** (#598 item 2). `cmd-and-ctrl.service`
(HomeLab#119) and `cmd-and-ctrl-bot.service` (this repo) both stop
restarting after 10 starts in 600 s and sit in `failed`, which is what
the monitoring agent's `UnitFailed` alert watches for. A unit that hit
that limit refuses even a manual `systemctl restart` until the 600 s
have passed, so every restart CD does (the server on both hosts, the bot
on production, and the weekly Scryfall refresh's server restart) runs
`sudo systemctl reset-failed <unit> || true` first: a fix deployed
minutes after a crash loop still starts. By hand, do the same:

```sh
sudo systemctl reset-failed cmd-and-ctrl && sudo systemctl restart cmd-and-ctrl
```

**What a restart cost.** [ADR 0044](decisions/0044-surviving-a-deploy.md)
decision 1 and its 2026-09-24 amendment (#524): the server logs what a
deploy costs each live table on the way down and the way back up, so
"did that restart rewind anybody" is a `journalctl` search rather than
a question for the players.

At SIGTERM, after the HTTP listener closes, the server first writes every
table's held restore point (restore points are written at most once per
`CMDCTRL_RESTORE_POINT_INTERVAL`, default 5 s, #3823), and writes them
again once the hub and the bots have stopped, so nothing that landed in
between is lost. A graceful restart therefore rewinds a table no
further than its last clean state, as before the rate limit; only a
crash or `SIGKILL` can cost up to one interval more. A write that fails
(`restore point write failed`) is tried again once per interval, and by
the second of those two passes. Then, before the
hub drops any connection, one line per live game:

```
level=INFO msg="shutdown census: game" game_id=d3b53ef1-… archived=false clean=true seq=1 has_restore_point=true restore_seq=1 seq_behind=0 restore_age=0s
level=WARN msg="shutdown census: game" game_id=761b8df2-… archived=true clean=false seq=2 has_restore_point=true restore_seq=1 seq_behind=1 restore_age=0s continuations=1 continuation_labels="[stack effect: named continuation for the log test]"
level=INFO msg="shutdown census: summary" games=2 clean=1 would_rewind=1 actions_rewound=1
```

`clean=true` means the table's CURRENT state is itself a usable restore
point — a restart right now would not rewind it at all. `clean=false`
names what's blocking it (`continuation_labels`, the same census the
catalog census tooling uses) and `seq_behind` is how many actions have
happened since the last state a restart CAN rebuild exactly. `WARN`
level is what makes `journalctl -u cmd-and-ctrl -p warning` after a
deploy answer "which tables rewound" directly. `archived=true` is a
retired table (`GET /games?archived=1`) — expected to show up here,
since archiving keeps the room registered.

At boot, `RestoreFromDisk` is timed (the number [ADR 0044](decisions/0044-surviving-a-deploy.md)'s
measurement task asks for, to confirm or refute that startup rather
than this pass dominates the restart window) and each restored game's
line grows a `restore_point_age`:

```
level=ERROR msg="restore point written by a newer server; game abandoned (file kept for roll-forward)" game_id=87516ae4-… path=/var/lib/cmd_and_ctrl/data/restore/87516ae4-….json err="game: snapshot schema is newer than this server understands: file is v7, this server reads up to v6"
level=INFO msg="game restored" game_id=b151d7c9-… seq=1 state=active turn=1 seats=2 captured_at=2026-09-24T16:14:11.919Z restore_point_age=0s
level=INFO msg="restore pass complete" restored=1 ended=0 abandoned=1 abandoned_reasons=map[schema_too_new:1]
level=INFO msg="restore from disk complete" duration=118ms resumed=1
```

`abandoned_reasons=map[list_error:1]` is not one table: the `restore/`
directory itself could not be listed, so no table came back. Every file and
every row is kept. Fix the directory, then restart or
`POST /admin/capacity/restore-deferred`.

`restore_point_age` is how stale that table's restore point was — how
long it had been since a clean boundary, at the moment the PREVIOUS
process wrote it. It does not say how far the table rewound: that is the
restored seq against the seq the previous process was showing to
clients right before it stopped. The shutdown census line above carries
it (`seq_behind`) for the process that is stopping, and since #3037 the
process that stops also leaves a record for the next boot to compare
against, which is what the metrics below are made from.

#### Reading a deploy's cost from the metrics

(#3037, ADR 0195 phase 0: the numbers the overlap deploy's 10-minute
deadline and the memory budget wait on.) Every deploy starts a new
process, so each series below is one deploy's reading and the next
deploy replaces it. They are on the **Engine and bots** dashboard, in
the *Deploy cost* row at the bottom; pick `prod` in the env picker.
Prometheus keeps them for a year, so the row's time-series panels draw
one step per deploy.

| Question | Metric | Panel |
|---|---|---|
| How long until the server could serve? | `cmdctrl_boot_ready_seconds`: process start until the listener is bound | *Last boot: ready after*, *Boot to ready, by deploy* |
| Where did that time go? | `cmdctrl_boot_phase_seconds{phase}`: `database`, `card_index`, `restore`. The rest is package init and wiring | *Last boot: phases* |
| How long did nothing answer? | `cmdctrl_boot_downtime_seconds`: the previous process's shutdown record to this process starting. NaN if it left none | *Last boot: time down* |
| How many tables came back, ended or were lost? | `cmdctrl_boot_restore_games{outcome}`: `restored`, `ended`, `abandoned` (existing); `cmdctrl_boot_restore_deferred_games` for the load cap; `cmdctrl_boot_restore_quarantined_games` for tables busy in recent crashes ([ADR 0244](decisions/0244-a-panic-costs-one-table.md)) | *Last boot: restored* and its neighbours |
| How many were rewound? | `cmdctrl_boot_rewound_games` | *Last boot: tables rewound* |
| By how much? | `cmdctrl_boot_rewind_actions` and `cmdctrl_boot_rewind_seconds`: one observation per restored table, 0 for a table that came back where it stood. The `le="0"` bucket is the tables that did not rewind; `_sum` is the total | *Actions rewound per restored table*, *Play rewound per restored table* |
| How long did a table wait for its first frame? | `cmdctrl_boot_first_frame_seconds`: process start until the first snapshot frame went to any client of a restored table | *First frame after boot* |
| Did the shutdown flush each table? | `cmdctrl_boot_previous_shutdown_games{flush}`: `written`, `nothing_pending`, `failed`, `no_restore_point` | *Previous shutdown: tables by flush* |
| How much memory? | `process_resident_memory_bytes`, `go_memstats_heap_inuse_bytes` (standard) against `cmdctrl_games{state="active"}` | *Memory against live tables* |

How they are made, and what they cannot say:

- **The shutdown side is a file.** A stopped process cannot be scraped,
  so after the second restore-point flush the server writes
  `<data>/deploy/shutdown-record.json` (per table: last commit seq,
  restore point seq, whether the live state was clean, and what the flush
  did) and logs `shutdown record written` with the totals. The next boot
  reads it, **removes it**, and compares each restored table's restore
  point with that last commit. Not backed up, on purpose.
- **First deploy after this ships has no record.** The process that
  stops is the old build, which writes none. That boot reports ready
  time, phases, restore counts and first frames; `cmdctrl_boot_downtime_seconds`
  is NaN and the rewind histograms are empty. That deploy's rewind is in
  the old process's `shutdown census: summary` line (`would_rewind`,
  `actions_rewound`), on the Logs dashboard's census panel or with
  `{env="prod", unit="cmd-and-ctrl.service"} |= "shutdown census"`.
  Dev rehearses the new path on every `develop` deploy, so compare.
- **A crash leaves no record**, so the boot after one has no rewind
  numbers either. A downtime of many minutes means the server sat
  stopped, not that a deploy was slow.
- **Seconds rewound is an upper bound.** It runs from when the table's
  restore point was captured to the shutdown, not from the last action
  lost. `cmdctrl_boot_rewind_actions` is exact.
- **First frame includes the players' reconnect backoff** and is zero-
  based at process start, so add `cmdctrl_boot_downtime_seconds` to get
  from the old server going quiet to the first frame. A table nobody
  reconnects to before the next deploy is never observed. A spectator's
  or an admin's connection counts as a frame for the table.
- **Ready is "listener bound"**, after the restore pass, the card
  index and every wiring step. Clock zero is the metrics package's
  initialisation, within milliseconds of the Go runtime starting;
  `time() - process_start_time_seconds` includes the exec as well.
- **Per-table lines** are in the journal: `deploy cost: table rewound`
  (WARN, with the actions and seconds behind), `deploy cost: previous
  shutdown compared` (the totals) and `deploy cost: first frame after
  boot`. Metrics carry no game ids (ADR 0123 §3); these lines do.

Reading one deploy: ready time and `restore` against the 10-minute
deadline of ADR 0195; `rewound` and the 95th percentile of actions
against whether a deploy gate (#3038) is worth building; the first-frame
median against what players feel; memory against the 4 GB the overlap
needs.

**Resetting preview state.** Preview games are disposable:

```sh
sudo systemctl stop cmd-and-ctrl
sudo find /var/lib/cmd_and_ctrl/data/games -mindepth 1 -delete
sudo systemctl start cmd-and-ctrl
```

Check `hostname` first. The command is identical on both boxes, which
is convenient right up until it isn't.

### Rolling back production

(#3339.) Every deploy sets the release it replaces aside on the host, under
`/opt/cmd_and_ctrl` (owned by `krkn`): `server/bin/cmd_and_ctrl-server.prev`,
`bot/bin/cmd_and_ctrl-bot.prev` (production) and `prev/client/` (a copy of
the web root). One release back, no more. A re-run of the same release
(a failed job, a retry) leaves them alone, so they always hold the last
*different* release. `scripts/keep-previous-release.sh` does it.

To undo a bad production deploy: Actions, "cmd_and_ctrl rollback prod",
Run workflow on branch `main`, type `rollback`. It uses the `prod`
environment, so it has the same deploy key, branch policy and reviewers
as `cmdctrl-cd-prod`. It swaps server, client and bot back
(`scripts/rollback-release.sh`), restarts, and runs the authenticated
smoke request (`scripts/smoke-release.sh`: `GET /config` reports the
right env, then an admin login and `GET /games`). That is the same
request every deploy now makes after its restart. No build, no CI.

- **It is a swap.** The release you rolled back from becomes the new
  `.prev`, so running it again rolls forward.
- **Revert main next.** The rollback moves the host, not the branch; the
  next promotion would redeploy the bad release. Open a `hotfix/*` PR
  reverting it first.
- **The database is not rolled back.** If the bad release ran a migration
  the older binary may refuse to start, and the smoke request then fails.
  Follow "Rolling back past ..." below for that migration (stop the
  service, run its steps, start it), then re-run the smoke by hand.
- **Compressed replays need the newer binary.** A release from before #7511
  finds no `.jsonl.zst`, so finished games look as if they had no replay. The
  files are intact and read again after rolling forward; to use them on the
  old release, run `zstd -d --rm replays/*.zst` in the data directory.
- **Nothing kept yet?** On a host that has not deployed since #3339 landed
  there is no `.prev` and the job fails saying so. The first deploy
  after it writes one.
- **Further back than one release.** `main` builds are kept 7 days as
  workflow artifacts (develop's are still deleted after the deploy): download
  `cmdctrl-server-bin` from the run page, or revert and promote.
- **A hand rollback** is the same swap: `mv` each `.prev` over its file,
  `rsync -a --delete /opt/cmd_and_ctrl/prev/client/ /var/www/cmdctrl-client/`,
  `sudo systemctl restart cmd-and-ctrl`.

**Rolling back past the lobby database.** Since S34 sub-PR 3
([ADR 0051](decisions/0051-user-database.md) decision 4) the lobby's
half of a game is rows in `db/cmdctrl.sqlite`. The first boot of that
binary imported every `lobby/<id>.json` and renamed it
`<id>.json.imported`. It deleted none of them. An older binary reads
only `lobby/*.json`, so rename them back before you start it:

```sh
sudo systemctl stop cmd-and-ctrl
sudo find /var/lib/cmd_and_ctrl/data/lobby -name '*.json.imported' -exec sh -c 'mv -n "$1" "${1%.imported}"' _ {} \;
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

`mv -n` never overwrites a `.json` that is already there. Two things
the rollback cannot bring back. A game **created** after the upgrade has
no file, so the older binary drops it. The invite tokens in each file
are the originals, and every old link works again. When you roll
forward again, the importer renames the files once more. For a game
that already has a row, the row wins, so a change the older binary made
to that game's seats in the meantime is not carried forward. A game
created during the rollback is imported as new.

**Rolling back past a database migration.** Migrations are forward-only
and an older binary refuses a schema newer than it knows
(`db.ErrSchemaTooNew`): it will not start. When the migrations it does
not know only ADD tables, undo them by hand before starting the older
binary. Migration 0006 (ADR 0095, the deck-request tables) is that
shape:

```sh
sudo apt-get install -y sqlite3   # not on the hosts by default
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE deck_request_asks; DROP TABLE deck_requests; DELETE FROM schema_migrations WHERE version = 6;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only the deck-request dedup rows and the per-person request
history; rolling forward recreates the empty tables. A migration that
changes an existing table cannot be undone this way — restore
`db/cmdctrl.backup.sqlite` (or the nightly off-site copy) instead.

Migration 0008 (ADR 0110, "remember me") adds two tables
(`user_settings`, `table_setups`) and two nullable columns
(`users.last_deck`, `decks.source_url`), and rebuilds `seats` so that
`deck_id` is `ON DELETE SET NULL`. An older binary refuses the v8 schema.
The additions can be undone by hand (SQLite 3.35 or newer for
`DROP COLUMN`); the `seats` rebuild is harmless to an older binary and
is left alone, and rolling forward again rebuilds it a second time
with the same result:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE user_settings; DROP TABLE table_setups; ALTER TABLE users DROP COLUMN last_deck; ALTER TABLE decks DROP COLUMN source_url; DELETE FROM schema_migrations WHERE version = 8;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every person's synced settings, remembered table setup, last
deck and the links saved beside imported decks (the decks themselves
stay). `TestMigration0008RollbackByHand` runs exactly this sequence and
then rolls forward.

Migration 0009 (ADR 0112, player mode) adds one column,
`users.admin_mode_at` (`INTEGER NOT NULL DEFAULT 0`). An older binary
refuses the v9 schema. Drop the column by hand (SQLite 3.35 or newer):

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE users DROP COLUMN admin_mode_at; DELETE FROM schema_migrations WHERE version = 9;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only who had admin mode on. The older binary treats every
allowlisted person as an admin on every request, as before ADR 0112.
Rolling forward again recreates the column at 0, so everyone starts in
player mode. `TestMigration0009RollbackByHand` runs exactly this
sequence and then rolls forward.

Migration 0010 (ADR 0124, admin views) adds one nullable column,
`seats.agent_client`, the MCP client of a seat an AI agent plays. An
older binary refuses the v10 schema. Drop the column by hand (SQLite
3.35 or newer):

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE seats DROP COLUMN agent_client; DELETE FROM schema_migrations WHERE version = 10;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only the agent badge of a table whose restore point is gone:
a restored table still takes its badge from the engine snapshot.
Rolling forward again recreates the column empty, with no backfill.
`TestMigration0010RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0011 (ADR 0128, playmats) adds one nullable column,
`users.playmat_id`, the uuid of a person's playmat image. An older
binary refuses the v11 schema. Drop the column by hand (SQLite 3.35 or
newer):

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE users DROP COLUMN playmat_id; DELETE FROM schema_migrations WHERE version = 11;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs everyone their playmat: the images stay on disk under
`<data dir>/playmats/` as files nothing points at, and can be deleted.
Rolling forward again recreates the column empty, with no backfill, so
people upload again. `TestMigration0011RollbackByHand` runs exactly this
sequence and then rolls forward.

Migration 0012 (ADR 0128 amendment) adds one nullable column,
`users.playmat_wash`, how dark each person wants their playmat under
the cards. An older binary refuses the v12 schema. Drop the column by
hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE users DROP COLUMN playmat_wash; DELETE FROM schema_migrations WHERE version = 12;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only each person's chosen darkness: every playmat is drawn at
the default 58% again. Rolling forward again recreates the column empty.
`TestMigration0012RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0013 (ADR 0128 §11, three saved playmats) adds one table,
`user_playmats`, one row per saved playmat (user, slot 1 to 3, image
id), and backfills every existing `users.playmat_id` into slot 1. An
older binary refuses the v13 schema. Drop the table by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE user_playmats; DELETE FROM schema_migrations WHERE version = 13;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

`users.playmat_id` is not touched, and keeps pointing at the **active**
mat, so the older binary finds the one playmat it knew. It costs the
other saved mats: their files stay under `<data dir>/playmats/` as files
nothing points at, and can be deleted. Rolling forward again recreates
the table and backfills the active mat into slot 1, so a person who had
three is back to one. `TestMigration0013RollbackByHand` runs exactly
this sequence and then rolls forward.

Migration 0023 (ADR 0165, game statistics) adds three tables,
`game_stats`, `seat_stats` and `seat_card_stats`, derived from finished
games. An older binary refuses the v23 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE seat_card_stats; DROP TABLE seat_stats; DROP TABLE game_stats; DELETE FROM schema_migrations WHERE version = 23;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

Nothing is lost that cannot be computed again: every row is derived from
a game's record and replay. Rolling forward recreates the tables empty,
and games that end afterwards get a record. Older games need the
backfill (#3365). `TestMigration0023RollbackByHand` runs exactly this
sequence and then rolls forward.

**Backfilling game statistics** (ADR 0165 §6, #3365). Games that ended
before migration 0023 have no statistics record, and a bump of
`gamestats.Version` makes every older record stale.
`cmd/statsbackfill` computes them from each ended game's replay
(`<data dir>/replays/<game id>.jsonl`) and stores them with
`source = replay`. It skips games that already have a current-version
record, so it is safe to run again. `-dry-run` prints what it would
compute and writes no records. (It still opens the database the way the
server does, which applies any pending migrations; run it from the same
release the server is on.) The binary is not part of CD. Build it
on a workstation and copy it to the host:

```sh
cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o statsbackfill ./cmd/statsbackfill
scp statsbackfill <host>:/tmp/
# on the host
sudo -u cmdctrl /tmp/statsbackfill -data-dir /var/lib/cmd_and_ctrl/data -dry-run
sudo -u cmdctrl /tmp/statsbackfill -data-dir /var/lib/cmd_and_ctrl/data
```

Run it as `cmdctrl`, the owner of the 0600 database. The server can
keep running: the database is in WAL mode with a 5 s busy timeout on
every connection, each game's record is one short transaction, and the
tool writes only the statistics tables. Stop the server only if
you see `database is locked` failures; a failed game is reported and the
run goes on, and the exit status is 1 if any failed. A record whose log
had a hole is stored with `log_complete = 0` (the summary marks it).
Games with no replay file, such as ones whose files were deleted with
the game, are skipped.

Version 2 (ADR 0217, migration 0029) makes every version-1 record stale,
so **run it once on each host after the release that brings migration
0029**. It now reads each replay twice: once to merge the log, as
before, and once for the turn samples. It loads the Scryfall dump
(`<data dir>/scryfall/default-cards.json`, or `-scryfall-dump <path>`)
for the deck hash and the mana sources; without one it says so and goes
on, leaving `deck_hash` empty and reading mana off the replay's views. It
holds the card index in memory (about 1 GB, as the server does), so on a
4 GB host run it when the tables are quiet. Measured on four-seat arena
games (#4880's PR), it does about one game every 4.5 s, so a thousand
games take about 75 minutes. A record whose replay was not read whole
(missing its last line, or never reaching the ended game) is stored with
`frames_complete = 0`, and the summary marks it `(frames incomplete)`.

Version 3 (#9021, #9022; no migration) makes every older record stale, so
**run it once more on each host after the release that brings it**. It
gives a seat that was out before the end its commanders, deck hash, cast
cards and commander damage back, and a game several players won at once
its win kind. What only the live record knew is kept: a combo the loop
breaker found, and the counts of a game whose replay log has a hole. It
cannot repair a game whose replay is gone (skipped, and its old record
stays), or one whose replay does not hold the frame from before the seat
left: that seat gets its commanders if its final board names them, and no
deck hash.

Version 4 (#9373; no migration) makes every older record stale, so **run
it once more on each host after the release that brings it**. It gives a
draw to both players of a drawn match, and to the players who went out
together at the end of a drawn game, who until then had a loss. A game
whose replay is gone keeps its old record.

Migration 0022 (ADR 0162, Discord DM notifications) adds the
`notification_prefs` table: each person's three notification switches
and when Discord last refused a DM to them. An older binary refuses the
v22 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE notification_prefs; DELETE FROM schema_migrations WHERE version = 22;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every switch: rolling forward again recreates the table empty,
so everyone is back to off and has to opt in again.
`TestMigration0022RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0024 (ADR 0174, the results feed) adds `games.results` (0 or 1,
default 0). An older binary refuses the v24 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE games DROP COLUMN results; DELETE FROM schema_migrations WHERE version = 24;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

Nothing else is stored: a results post is made once, when the game ends,
and a post already in #game-results stays there. Rolling forward again
recreates the column with every table opted out.
`TestMigration0024RollbackByHand` runs exactly this sequence and then rolls
forward.

Migration 0025 (ADR 0182, your own model key for AI seats) adds the
`model_keys` table (each person's sealed key, its last four characters,
provider, model, limits, counts and dates) and two nullable columns,
`seats.bot_key_user_id` and `seats.bot_key_model`, on a bot that runs on
its owner's key. An older binary refuses the v25 schema. First end any
active table with an own-key bot if the server has no model of its own
(the older binary cannot build that seat). Then drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE model_keys; ALTER TABLE seats DROP COLUMN bot_key_user_id; ALTER TABLE seats DROP COLUMN bot_key_model; DELETE FROM schema_migrations WHERE version = 25;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every saved key: rolling forward again recreates the table empty,
so everyone who had added one adds it again in Settings › AI opponents.
`TestMigration0025RollbackByHand` runs exactly this sequence and then rolls
forward.

Migration 0031 (ADR 0211, closing idle tables, #4562) adds two nullable
columns, `games.last_active_at` and `games.closed_reason`. An older binary
refuses the v31 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE games DROP COLUMN closed_reason; ALTER TABLE games DROP COLUMN last_active_at; DELETE FROM schema_migrations WHERE version = 31;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only the idle clocks: every table's clock starts again when the
newer binary next loads it, and a table the sweep closed stays archived
(the older binary has no idle sweep, so nothing more is closed). Its
reason is lost, so My games and the admin views show it as an ordinary
archive. `TestMigration0031RollbackByHand` runs exactly this sequence and
then rolls forward.

Migration 0032 (ADR 0213 slice 3, friends and blocks, #3313) adds four
tables, `friendships`, `friend_requests`, `user_blocks` and
`social_prefs`. An older binary refuses the v32 schema. Drop them by
hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE social_prefs; DROP TABLE user_blocks; DROP TABLE friend_requests; DROP TABLE friendships; DELETE FROM schema_migrations WHERE version = 32;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every friendship, pending request, personal block and social
setting: rolling forward again recreates the tables empty, so people
ask again and block again. The older binary's DM invite route goes back
to tablemates only, with no blocks to apply.
`TestMigration0032RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0033 (ADR 0220 slice 2, pods, #4880) adds four tables, `pods`,
`pod_members`, `pod_invites` and `pod_suggestion_dismissals`. An older
binary refuses the v33 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE pod_suggestion_dismissals; DROP TABLE pod_invites; DROP TABLE pod_members; DROP TABLE pods; DELETE FROM schema_migrations WHERE version = 33;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every pod, membership, pending invite and dismissal: rolling
forward again recreates the tables empty, so people make their pods
again. `stats_prefs.share_pods` stays and does nothing until then.
`TestMigration0033RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0034 (ADR 0215 slice 2, scheduled tables, #3321) adds two
tables, `scheduled_tables` and `scheduled_rsvps`. An older binary refuses
the v34 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE scheduled_rsvps; DROP TABLE scheduled_tables; DELETE FROM schema_migrations WHERE version = 34;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every scheduled table and reservation: rolling forward again
recreates the tables empty. A table that already opened from a plan is an
ordinary table and stays. `TestMigration0034RollbackByHand` runs exactly
this sequence and then rolls forward.

Migration 0035 (ADR 0163, Discord Linked Roles, #3323) adds one nullable
column, `identities.role_connection_token`, the sealed refresh token of a
person's Linked Roles grant. An older binary refuses the v35 schema. Drop
it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE identities DROP COLUMN role_connection_token; DELETE FROM schema_migrations WHERE version = 35;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every link: the Discord profiles keep the numbers last pushed
until each person unlinks or links again, and rolling forward recreates
the column empty, so everyone is unlinked until they link again.
`TestMigration0035RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0036 (ADR 0222, the format of a saved deck, #2352) adds one
column, `decks.format`, defaulting to `commander`. An older binary refuses
the v36 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE decks DROP COLUMN format; DELETE FROM schema_migrations WHERE version = 36;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs which saved decks were Standard decks: rolling forward recreates
the column, and every deck reads as a Commander deck until it is saved
from a Standard table again. `TestMigration0036RollbackByHand` runs exactly
this sequence and then rolls forward.

Migration 0037 (ADR 0222 §3, the games of a match, #5436) adds one table,
`match_games`: a row for each game of a best-of-three, keyed by the table
and the game's number. An older binary refuses the v37 schema. Drop it by
hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE match_games; DELETE FROM schema_migrations WHERE version = 37;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs the per-game results of every best-of-three played so far. Each
match keeps its own result, which is on the `games` and `seat_stats` rows.
Rolling forward recreates the table empty; `cmd/statsbackfill` writes a
match's games again when it recomputes that table's record from its
replay. `TestMigration0037RollbackByHand` runs exactly this sequence and
then rolls forward.

Migration 0046 (ADR 0213 slice 5, friends join or watch, #3313) adds three
on-or-off columns: `games.friends_join`, `games.friends_watch` and
`notification_prefs.friends`. An older binary refuses the v46 schema. Drop
them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE games DROP COLUMN friends_join; ALTER TABLE games DROP COLUMN friends_watch; ALTER TABLE notification_prefs DROP COLUMN friends; DELETE FROM schema_migrations WHERE version = 46;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs each table's two friends settings and everyone's "Friend requests
and invites" DM switch: rolling forward recreates the columns off.
In-app invites and asks are never written down, so there is nothing else to
lose. `TestMigration0046RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0047 (ADR 0213 slice 6, Discord status, #3313) adds one on-or-off
column, `social_prefs.discord_status`. An older binary refuses the v47
schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE social_prefs DROP COLUMN discord_status; DELETE FROM schema_migrations WHERE version = 47;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs everyone's "Show my Discord status" switch: rolling forward
recreates the column off. The statuses themselves were never written down.
`TestMigration0047RollbackByHand` runs exactly this sequence and then rolls
forward.

Migration 0048 (ADR 0213 slice 7, the friend link, #3313) adds one table,
`friend_codes`. An older binary refuses the v48 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE friend_codes; DELETE FROM schema_migrations WHERE version = 48;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every friend link: rolling forward recreates the table empty, so
each link stops working and people make new ones. Friend requests already
sent stay. `TestMigration0048RollbackByHand` runs exactly this sequence and
then rolls forward.

Migration 0049 (ADR 0215 slice 9, seats saved for friends on a scheduled
table, #3321) adds one table, `scheduled_saved`. An older binary refuses
the v49 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE scheduled_saved; DELETE FROM schema_migrations WHERE version = 49;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs every seat saved for a friend that was not yet answered: the
older binary deals those seats to the list. Reservations already made,
including the ones that took a saved seat, stay.
`TestMigration0049RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0050 (ADR 0215's amendment of 2026-12-27, the "time changed"
note, #8877) adds two nullable columns, `scheduled_tables.moved_at` and
`moved_from`. An older binary refuses the v50 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE scheduled_tables DROP COLUMN moved_at; ALTER TABLE scheduled_tables DROP COLUMN moved_from; DELETE FROM schema_migrations WHERE version = 50;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs the note on tables already moved: their start stays, and nothing
says it changed. `TestMigration0050RollbackByHand` runs exactly this
sequence and then rolls forward.

Migration 0029 (ADR 0217 §1, game statistics version 2, #4880) adds three
tables, `seat_turn_stats`, `seat_target_stats` and `seat_card_seen`, and
new nullable columns on `game_stats` (`frames_complete`, `win_kind`,
`win_turn`, `combo_rule`) and `seat_stats` (turn position, deck hash, how
the seat left, land drops, screw, flood and colour screw, the attack
share's sums, commander casts, life lost to combat). An older binary
refuses the v29 schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite <<'SQL'
DROP TABLE seat_card_seen; DROP TABLE seat_target_stats; DROP TABLE seat_turn_stats;
ALTER TABLE game_stats DROP COLUMN frames_complete; ALTER TABLE game_stats DROP COLUMN win_kind;
ALTER TABLE game_stats DROP COLUMN win_turn; ALTER TABLE game_stats DROP COLUMN combo_rule;
ALTER TABLE seat_stats DROP COLUMN turn_position; ALTER TABLE seat_stats DROP COLUMN deck_hash;
ALTER TABLE seat_stats DROP COLUMN out_kind; ALTER TABLE seat_stats DROP COLUMN out_by_seat;
ALTER TABLE seat_stats DROP COLUMN own_turns; ALTER TABLE seat_stats DROP COLUMN land_drops_hit;
ALTER TABLE seat_stats DROP COLUMN land_drops_missed; ALTER TABLE seat_stats DROP COLUMN screw_turns;
ALTER TABLE seat_stats DROP COLUMN flood_turns; ALTER TABLE seat_stats DROP COLUMN colour_screw_turns;
ALTER TABLE seat_stats DROP COLUMN screw_game; ALTER TABLE seat_stats DROP COLUMN flood_game;
ALTER TABLE seat_stats DROP COLUMN colour_screw_game; ALTER TABLE seat_stats DROP COLUMN creatures_eligible;
ALTER TABLE seat_stats DROP COLUMN creatures_attacked; ALTER TABLE seat_stats DROP COLUMN commander_casts;
ALTER TABLE seat_stats DROP COLUMN commander_first_cast_turn; ALTER TABLE seat_stats DROP COLUMN life_lost_to_combat;
DELETE FROM schema_migrations WHERE version = 29;
SQL
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only derived rows: every record keeps its version-1 fields.
Rolling forward again recreates the tables empty, and the records the
newer binary wrote still say `stats_version = 2`. Mark them stale with
`UPDATE game_stats SET stats_version = 1 WHERE stats_version = 2` and run
the backfill below to compute them again. `TestMigration0029RollbackByHand`
runs exactly this sequence and then rolls forward.

Migration 0028 (#4135, the cards each deck request listed) adds one
table, `deck_request_cards`. An older binary refuses the v28 schema. Drop
it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "DROP TABLE deck_request_cards; DELETE FROM schema_migrations WHERE version = 28;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only the memory of which cards each request listed; a deck update
falls back to the older "what the old version was missing" rule until new
requests fill it again. `TestMigration0028RollbackByHand` runs exactly this
sequence and then rolls forward.

Migration 0027 (#3671, a saved deck's estimated power level) adds one
nullable column, `decks.power_level`. An older binary refuses the v27
schema. Drop it by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE decks DROP COLUMN power_level; DELETE FROM schema_migrations WHERE version = 27;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

Every deck's rating is lost; rate them again with
`PUT /admin/decks/{id}/power`. `TestMigration0027RollbackByHand` runs
exactly this sequence and then rolls forward.

Migration 0026 (ADR 0177, a bot standing in for an away player) adds two
nullable columns, `seats.stand_in` and `seats.stand_in_since`. An older
binary refuses the v26 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE seats DROP COLUMN stand_in; ALTER TABLE seats DROP COLUMN stand_in_since; DELETE FROM schema_migrations WHERE version = 26;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

A seat a bot was playing comes back with nobody playing it, and its
player plays it again when they rejoin. `TestMigration0026RollbackByHand`
runs exactly this sequence and then rolls forward.

Migration 0021 (ADR 0161, the #lfg board) adds `games.lfg` (0 or 1,
default 0) and `games.lfg_message_id` (nullable). An older binary refuses
the v21 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE games DROP COLUMN lfg; ALTER TABLE games DROP COLUMN lfg_message_id; DELETE FROM schema_migrations WHERE version = 21;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

An older binary knows nothing of #lfg, so any live posts stay in the
channel until they are deleted there by hand: before dropping the columns,
`SELECT lfg_message_id FROM games WHERE lfg_message_id IS NOT NULL` lists
them. Rolling forward again recreates both columns with every table opted
out, and the manager never touches a message no row names.
`TestMigration0021RollbackByHand` runs exactly this sequence and then rolls
forward.

Migration 0020 (ADR 0159, table voice rooms) adds `games.voice_room`
(0 or 1, default 0) and `games.voice_channel_id` (nullable). An older
binary refuses the v20 schema. Drop them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE games DROP COLUMN voice_room; ALTER TABLE games DROP COLUMN voice_channel_id; DELETE FROM schema_migrations WHERE version = 20;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

An older binary knows nothing of voice rooms, so any live ones stay in
the Discord category until they are deleted there by hand. Rolling
forward again recreates both columns with voice off on every table, and
its boot reconcile deletes every channel in the category, since no table
claims one. `TestMigration0020RollbackByHand` runs exactly this sequence
and then rolls forward.

Migration 0019 (ADR 0156, the sign-up gate) adds two nullable columns,
`users.access_checked_at` and `users.access_result`, the gate's last
answer for each person. An older binary refuses the v19 schema. Drop
them by hand:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "ALTER TABLE users DROP COLUMN access_checked_at; ALTER TABLE users DROP COLUMN access_result; DELETE FROM schema_migrations WHERE version = 19;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

It costs only the admin view's "Discord role" line. An older binary
also has no gate, so anyone can sign in until the newer one is back.
Rolling forward again recreates both columns empty ("unchecked").
`TestMigration0019RollbackByHand` runs exactly this sequence and then
rolls forward.

Migration 0018 (#3071) changes data only: the pre-built deck
`izzet-aggro` was renamed `mono-red-aggro`, and the migration rewrites
that ID in `users.last_deck` and in the bots of `table_setups`. An older
binary refuses the v18 schema. To roll back, put the old ID back and
forget the version:

```sh
sudo systemctl stop cmd-and-ctrl
sudo sqlite3 /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite \
  "UPDATE users SET last_deck = json_set(last_deck, '$.id', 'izzet-aggro') WHERE json_valid(last_deck) AND json_extract(last_deck, '$.kind') = 'prebuilt' AND json_extract(last_deck, '$.id') = 'mono-red-aggro'; UPDATE table_setups SET body = replace(body, '\"deck_id\":\"mono-red-aggro\"', '\"deck_id\":\"izzet-aggro\"'); DELETE FROM schema_migrations WHERE version = 18;"
# install the older binary, then:
sudo systemctl start cmd-and-ctrl
```

Skipping the two updates costs only a preselection: an older binary
does not know `mono-red-aggro`, so those people's last deck and the
remembered bots' deck are not found. Rolling forward again renames them.

**Session lifetimes.** A Discord sign-in from the login page mints an
identity session that lasts `CMDCTRL_IDENTITY_TTL` (default `720h`, 30
days; [ADR 0051](decisions/0051-user-database.md) decision 3). Seat,
spectator and admin sessions last `CMDCTRL_SESSION_TTL` (default `12h`).
Neither is set in `/etc/cmd_and_ctrl/env` by CD. Add the line by hand
to override one, then restart the service.

**Signing someone out.** A session that belongs to a user can be
withdrawn (ADR 0051 decision 6). That is every Discord sign-in, and every
seat claimed from one. The player can do it themselves with **Sign out
everywhere** in the header's account menu (the button with their name).
An admin can do it for anyone:

```sh
curl -s -X POST -H "Authorization: Bearer $ADMIN_SESSION" \
  https://cmd.labxp.io/admin/users/<user-id>/revoke-sessions
```

Take `<user-id>` from `sqlite3 db/cmdctrl.sqlite 'SELECT id, display_name FROM users'`.
The command is revocation only. Every session that user holds stops
validating at once, their open game sockets close, and no rows are
deleted. They can sign in with Discord again straight away. It survives
a restart, because it is `users.sessions_invalid_before`. Admin, guest
and spectator sessions have no user and cannot be revoked this way.
The only way to end one early is rotating `CMDCTRL_SESSION_KEY`, which
logs everyone out. A server with no database (`CMDCTRL_DATA_DIR` empty)
has no users, so both routes answer 503 or 403 there.

**A deploy failed at "Verify reported environment".** The service is
running but reports the wrong `CMDCTRL_ENV`. Check the env file on that
host. This failing on `main` is the serious direction — production came
up with dev features reachable — so treat it as an incident, not a
flake.

## Backups

Each host backs its data dir up every night to its own Cloudflare R2
bucket with [restic](https://restic.net/) (#1031,
[ADR 0051](decisions/0051-user-database.md) decision 1). HomeLab has a
single Proxmox node and nothing off it, so the off-node copy leaves the
lab entirely. HomeLab owns only the buckets
([krakenhavoc/HomeLab#58](https://github.com/krakenhavoc/HomeLab/issues/58)).
The job, its credentials and this runbook live here, and CD ships them
to both hosts on every deploy.

| Piece | Where |
|---|---|
| Script | [`scripts/backup-offsite.sh`](../scripts/backup-offsite.sh), deployed to `/opt/cmd_and_ctrl/scripts/` |
| Units | [`deploy/cmd-and-ctrl-backup.service`](../deploy/cmd-and-ctrl-backup.service) and [`.timer`](../deploy/cmd-and-ctrl-backup.timer), installed by the CD step "Ensure off-site backup" |
| Credentials | `/etc/cmd_and_ctrl/backup.env`, `root:cmdctrl 0640`, rewritten by CD on every deploy from the Actions secrets below. It is a separate file from the server's `env`, so the game server never loads R2 credentials |
| Rehearsal | [`scripts/restore-rehearsal.sh`](../scripts/restore-rehearsal.sh) with its [service](../deploy/cmd-and-ctrl-restore-rehearsal.service) and [timer](../deploy/cmd-and-ctrl-restore-rehearsal.timer); see [Restore rehearsal](#restore-rehearsal) |
| restic cache | `/var/cache/cmd-and-ctrl-backup` (the unit's `CacheDirectory=`) |

The unit runs as `cmdctrl` with the data dir mounted read-only. It has
network access and little else: `ProtectSystem=strict`, a system-call
filter and no capabilities. It cannot read the server's `env` or
`bot.env`.

### What is backed up

Relative to `/var/lib/cmd_and_ctrl/data`, whichever of these exist:

| Path | What |
|---|---|
| `db/cmdctrl.backup.sqlite` | the user database, as the server's hourly `VACUUM INTO` copy (`CMDCTRL_DB_BACKUP_INTERVAL`). **Not** the live `cmdctrl.sqlite` or its `-wal`/`-shm`: a file copy of a live WAL database is not a consistent database |
| `restore/`, `games/` | in-flight game state and snapshots |
| `lobby/` | game metadata and invite tokens |
| `replays/` | replay logs: `<id>.jsonl`, and `<id>.jsonl.zst` once a finished table has been quiet for an hour (`zstd -d` reads it) |
| `bugreports/` | reporter screenshots and pinned replays |
| `playmats/` | uploaded playmat images (ADR 0128). The database only holds the pointer, so without this directory a restore leaves every uploaded mat a dead link (#3340) |
| `deletions/` | the account-deletion ledger (ADR 0149, #3340): one line per deleted account, ids only. A restore re-applies it ([below](#restore-rehearsal)) |

**Not backed up:**

- `scryfall/`, `images/` and `avatars/`. These are caches that refill
  from Scryfall and Discord, and they are excluded explicitly.
- `/etc/cmd_and_ctrl/env`. HomeLab's Terraform writes it and CD fills
  in the rest. A rebuilt host generates a new session key, which logs
  every player out once.
- The binaries and the client, which CD redeploys.

The worst case loses about 25 hours of data: the database copy can be
up to an hour old when the nightly snapshot takes it.

### Schedule and retention

- **When:** nightly at 03:30 host time, plus up to 30 minutes of random
  delay. The timer has `Persistent=true`, so a night missed while the VM
  was down runs at the next boot.
- **Each run:** initialise the repository if there is none yet, back
  up, then run `restic forget --prune --keep-daily 7 --keep-weekly 4
  --keep-monthly 6`.
- **Retention is restic's.** Never add an R2 lifecycle rule to these
  buckets: deleting restic's pack files from under it corrupts the
  repository.
- **Weekly check:** on Sundays, `restic check --read-data-subset=5%`
  downloads and verifies a random 5% of the data.
- **Failures:** any failure fails the unit. Each successful run ends
  with one line in the journal:
  `backup-offsite: env=prod snapshot=1a2b3c4d added_bytes=… paths=6 check=no`.
- **Every run, good or bad,** records its exit code (and, when it is 0,
  the time) in `/var/lib/cmdctrl-metrics/backup.prom` for the
  [monitoring agent](#monitoring-agent). A host without that directory
  skips it; it never changes the run's exit code.

Cost: $0 at this size. The data is 1–2 GB compressed. R2's free tier
covers 10 GB-month of storage and 1M Class A operations a month, and
egress is free.

### Secrets and variables

These live in the repo's **GitHub environments**, `prod` and `dev`,
under the same four names in each. The deploy job runs in `prod` for a
push to `main` and in `dev` for a push to `develop`. Each environment's
deployment branch policy admits only that branch, so no other branch can
read production's values. (The other per-host values in
[Secrets](#secrets) are still repo-level with a `CMDCTRL_DEV_` twin;
they can move into the environments later, one at a time.)

| Kind | Name (in both `prod` and `dev`) | Value |
|---|---|---|
| variable | `CMDCTRL_R2_REPOSITORY` | `s3:https://<account_id>.r2.cloudflarestorage.com/cmd-and-ctrl-backup-<prod\|dev>` |
| secret | `CMDCTRL_R2_ACCESS_KEY_ID` | the Access Key ID of an R2 API token scoped to that bucket |
| secret | `CMDCTRL_R2_SECRET_ACCESS_KEY` | that token's Secret Access Key |
| secret | `CMDCTRL_RESTIC_PASSWORD` | the restic repository key |

All eight were created with placeholder values containing `REPLACE_ME`
(2026-09-19). A value that still contains `REPLACE_ME` counts as unset.

If any of the four is unset or a placeholder for the host being
deployed, CD emits a `::warning::` naming each one, then stops and
disables the timer. The deploy stays green. With all four set, CD installs `restic`
if the host lacks it, writes `backup.env` and enables the timer. It also
warns if the unit's last run failed.

> **The restic password is the only key to the backups.**
>
> - **Store it off-host.** Generate it once, store it in the password
>   manager **first**, then set the secret. GitHub secrets are
>   write-only. If the password manager copy is lost, nobody can ever
>   read the backups again.
> - **Never change it** once the repository exists. CD writes the secret
>   into `backup.env` on every deploy, and restic cannot open a
>   repository with a different password. Every backup after a change
>   fails with `wrong password or no key found`. If that happens,
>   restore the old secret value from the password manager and
>   redeploy.
> - **Keep it to one line with no `'`.** CD refuses a password with a
>   single quote or a newline. `openssl rand -base64 36` produces a
>   safe one.

### One-time setup

1. **Apply HomeLab#58.** R2 must be enabled on the account, and the
   prod and dev buckets must exist.
2. **Create the R2 API tokens.** In the Cloudflare dashboard, go to
   R2, then Manage R2 API Tokens.
   - Create two tokens with *Object Read & Write*, each restricted to
     **one** bucket.
   - Note each token's Access Key ID and Secret Access Key. The
     dashboard shows the secret only once.
   - Optionally, create a third token with *Object Read only* on the
     prod bucket, for restore rehearsals (below).
3. **Generate the passwords.** Generate two restic passwords, one per
   host, and save both in the password manager.
4. **Set the values.** The account ID is on the R2 overview page.

   ```sh
   for e in prod dev; do
     gh variable set CMDCTRL_R2_REPOSITORY --env "$e" \
       --body "s3:https://<account_id>.r2.cloudflarestorage.com/cmd-and-ctrl-backup-$e"
     gh secret set CMDCTRL_R2_ACCESS_KEY_ID     --env "$e"   # each one prompts for the value
     gh secret set CMDCTRL_R2_SECRET_ACCESS_KEY --env "$e"
     gh secret set CMDCTRL_RESTIC_PASSWORD      --env "$e"
   done
   ```

   Or edit them under Settings → Environments → `prod` / `dev`.

5. **Deploy.** Push to `develop`, then to `main`. Use a new push, not a
   rerun: a rerun of an older run uses that run's snapshot of the
   variables (see
   [deploy/README.md](../deploy/README.md#one-time-host-setup-repeat-after-every-rebuild),
   step 3). The "Ensure off-site backup" step should print
   `wrote /etc/cmd_and_ctrl/backup.env` and the timer's next run, with
   no warning.
6. **Take the first snapshot now**, rather than waiting for 03:30. On
   each host, run `sudo systemctl start cmd-and-ctrl-backup`. It blocks
   until it finishes, and it initialises the repository. Then check it
   as below.

### Checking on it

```sh
systemctl list-timers cmd-and-ctrl-backup.timer         # next and last run
systemctl status cmd-and-ctrl-backup --no-pager          # last result
journalctl -u cmd-and-ctrl-backup -n 50 --no-pager       # ends with the backup-offsite: summary line
```

To run restic by hand, run it the way the unit does: as `cmdctrl`,
with `backup.env`, which systemd reads as root.

```sh
sudo systemd-run --quiet --pipe --wait --collect \
  -p User=cmdctrl -p EnvironmentFile=/etc/cmd_and_ctrl/backup.env \
  -p CacheDirectory=cmd-and-ctrl-backup -E RESTIC_CACHE_DIR=/var/cache/cmd-and-ctrl-backup \
  restic snapshots
```

In place of `restic snapshots` you can run:

- `restic stats latest`;
- `restic check --read-data-subset=5%`;
- `/opt/cmd_and_ctrl/scripts/backup-offsite.sh --check`, which runs a
  full backup with the check on any day of the week.

### Restore rehearsal

A backup nobody has restored is a hope. `scripts/restore-rehearsal.sh`,
run on the 1st of each month at about 06:00 host time by
`cmd-and-ctrl-restore-rehearsal.timer` (installed and enabled by CD
together with the backup timer), restores the **latest snapshot of that
host's own bucket** into a scratch directory under
`/var/lib/cmd-and-ctrl-restore-rehearsal` and runs
`/opt/cmd_and_ctrl/server/bin/cmd_and_ctrl-restorecheck verify` on it:

- opens the database copy with the *current* binary, which applies every
  pending migration, so a migration that cannot run on real data fails
  here and not in a disaster;
- `PRAGMA integrity_check` and `foreign_key_check`;
- re-applies the deletion ledger (below) to the scratch copy;
- checks every `user_playmats` row has its image file in the snapshot.

It never touches the live data dir. The result goes to
`/var/lib/cmdctrl-metrics/restore-rehearsal.prom`:
`cmdctrl_restore_rehearsal_last_exit_code` and
`cmdctrl_restore_rehearsal_last_success_timestamp_seconds`. Alert
`RestoreRehearsalStale` (warning) fires when the last run failed or no run
has passed for 35 days. A host with no backup configured has no rehearsal
either: the timer is disabled with the backup timer.

```sh
systemctl list-timers cmd-and-ctrl-restore-rehearsal.timer
sudo systemctl start cmd-and-ctrl-restore-rehearsal      # run it now; blocks until done
journalctl -u cmd-and-ctrl-restore-rehearsal -n 50 --no-pager
```

To rehearse an older snapshot, add
`Environment=CMDCTRL_REHEARSAL_SNAPSHOT=<id>` with a drop-in
(`systemctl edit`), run it, and remove the drop-in.

### Deletions survive a restore

Self-serve account deletion (ADR 0149) leaves a tombstone **in the
database only**, so restoring an older database copy would bring
deleted accounts back with their decks, settings and Discord links. The
server therefore appends one line to `data/deletions/ledger.jsonl` after
every committed deletion: the account id and the time, and nothing else
(no name, no Discord id). The file is append-only and part of the
nightly backup, so the latest snapshot's ledger is a superset of any
older one's.

After **any** restore of the database, and before starting the server,
re-apply it:

```sh
sudo -u cmdctrl /opt/cmd_and_ctrl/server/bin/cmd_and_ctrl-restorecheck reapply \
  -data-dir /var/lib/cmd_and_ctrl/data -dry-run      # what it would delete
sudo -u cmdctrl /opt/cmd_and_ctrl/server/bin/cmd_and_ctrl-restorecheck reapply \
  -data-dir /var/lib/cmd_and_ctrl/data
```

It runs the same deletion transaction as the server (it skips the
"still seated at a live table" refusal, since the person asked to be
deleted before the restore point), removes the playmat files, and is safe
to run twice. If the database came from an *older* snapshot than the
ledger, restore the ledger from `latest` and pass it with
`-ledger /path/to/ledger.jsonl`. Limits: it covers the database and the
playmat files, and a deletion in the last hours before a total loss is
only as safe as the last nightly snapshot (up to about 25 hours). The
files of past games came from the snapshot too and may still name the
person: scrub them next, as below.

**Names left in past games' files** (#7969). Account deletions before
#7969 left the person's name in the log lines of the games they had
played. `cmd/deletionscrub` finds every seat whose account is deleted and
scrubs that game's replay, last view and restore point the way a deletion
does now. It also takes the name out of the table's name (#8242). **Do not
use a build from before #8242 with `-apply`:** it learns the name from the
log lines it then scrubs, and would leave the table names with nothing to
find it by. Nothing runs it: not the server, not CD. Build it on a
workstation from the release the server is on and copy it to the host:

```sh
cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o deletionscrub ./cmd/deletionscrub
scp deletionscrub <host>:/tmp/
# on the host, once it runs a release with #8242 in it
sudo -u cmdctrl /tmp/deletionscrub -data-dir /var/lib/cmd_and_ctrl/data          # counts, changes nothing
sudo -u cmdctrl /tmp/deletionscrub -data-dir /var/lib/cmd_and_ctrl/data -apply
```

It prints counts and game ids, never a name. The old name is read back
from the lines that say nothing else, such as the start of a turn; a line
that may hold a name it cannot place is replaced by "Not shown: this may
have named a deleted player", and `log lines not shown` counts those. The
server can keep running: only table names change in the database, each
file is replaced whole or not at all, and a game whose files were written
to in the last hour is reported as busy and skipped. A server that already
holds such a game in memory (it ended in the last seven days) can write
the name back, and it shows the old table names until it restarts, so
restart it after the run and run it once more; a second run changes only
what still needs it. The exit status is 1 if any game was busy or failed. A
scrubbed file cannot be put back except from a backup.

### Restore runbook: production's latest snapshot onto the dev host

Rehearse this at least once, which is the #1031 exit criterion, and
record the date on the issue. A real disaster restore onto a rebuilt
production host is the same procedure with production's own
`backup.env`, and without the warning below.

> **Warning:** afterwards the preview holds production's data: every
> account, deck and game, and **live invite tokens**. A production
> invite link works on `cmd-dev.labxp.io` once its host is swapped.
> Treat the dev host as production-sensitive until you reset it
> (step 7), and reset it soon. Sessions do not carry over, because each
> host has its own session key.

Run everything below **on the dev host**. Check `hostname` first.

1. **Stop the server and the dev backup timer.** If the timer keeps
   running, the next night backs production's data up into the dev
   bucket. The next `develop` deploy re-enables the timer, so do not
   merge to `develop` during the rehearsal.

   ```sh
   hostname                                    # cmd-and-ctrl-dev
   sudo systemctl stop cmd-and-ctrl cmd-and-ctrl-backup.timer
   ```

2. **Restore into a staging directory.** Dev's `backup.env` points at
   the dev bucket, so write production's four values into a root-only
   file. Use the read-only prod token if you made one, and take the
   prod password **from the password manager**.

   ```sh
   sudo install -m 0600 /dev/null /root/prod-restore.env
   sudo nano /root/prod-restore.env
   #   RESTIC_REPOSITORY='s3:https://<account_id>.r2.cloudflarestorage.com/<prod-bucket>'
   #   AWS_ACCESS_KEY_ID='…'
   #   AWS_SECRET_ACCESS_KEY='…'
   #   AWS_DEFAULT_REGION='auto'
   #   RESTIC_PASSWORD='…'
   sudo bash -c 'set -a; . /root/prod-restore.env; set +a
     restic --no-lock snapshots
     restic --no-lock restore latest --tag prod --target /var/tmp/cmdctrl-restore'
   ```

   `--no-lock` lets a read-only token read the repository. The staging
   tree mirrors the data dir: `/var/tmp/cmdctrl-restore/db/cmdctrl.backup.sqlite`,
   `/var/tmp/cmdctrl-restore/lobby/`, and so on.

3. **Put it in place.** The backup copy becomes the live database. The
   stale `-wal` and `-shm` files must go first: SQLite would replay a
   WAL left over from dev's old database into production's file.

   ```sh
   D=/var/lib/cmd_and_ctrl/data S=/var/tmp/cmdctrl-restore
   for d in restore replays lobby bugreports games playmats deletions; do
     if [ -d "$S/$d" ]; then sudo rm -rf "$D/$d"; sudo cp -a "$S/$d" "$D/$d"; fi
   done
   sudo install -d -o cmdctrl -g cmdctrl -m 0700 "$D/db"
   sudo rm -f "$D/db/cmdctrl.sqlite-wal" "$D/db/cmdctrl.sqlite-shm"
   sudo cp "$S/db/cmdctrl.backup.sqlite" "$D/db/cmdctrl.sqlite"
   ```

4. **Fix ownership and modes.** restic restores production's numeric
   owners, which need not match dev's `cmdctrl` user.

   ```sh
   sudo chown -R cmdctrl:cmdctrl "$D/db" "$D/restore" "$D/replays" "$D/lobby" "$D/bugreports" "$D/games" "$D/playmats" "$D/deletions"
   sudo chmod 0700 "$D/db"
   sudo chmod 0600 "$D/db/cmdctrl.sqlite"
   ```

   Then **re-apply the account deletions** ([Deletions survive a
   restore](#deletions-survive-a-restore)): `restorecheck reapply`,
   dry run first. Skipping this is how deleted accounts come back.

5. **Start and verify.**

   ```sh
   sudo systemctl start cmd-and-ctrl
   journalctl -u cmd-and-ctrl -n 50 --no-pager        # "lobby restored from disk", and no errors
   curl -s http://127.0.0.1:8080/config               # still "env":"dev"
   ```

   Then sign in at `https://cmd-dev.labxp.io`. Production's games should
   be in the lobby, and production's accounts should exist.

6. **Clean up the credentials and the staging copy.**

   ```sh
   sudo shred -u /root/prod-restore.env
   sudo rm -rf /var/tmp/cmdctrl-restore
   ```

7. **Reset dev** when the rehearsal is over. This is the
   [resetting preview state](#operating-notes) recipe, widened to
   everything the restore brought in, including the database:

   ```sh
   sudo systemctl stop cmd-and-ctrl
   for d in games lobby restore replays bugreports playmats deletions; do
     sudo find "/var/lib/cmd_and_ctrl/data/$d" -mindepth 1 -delete
   done
   sudo rm -f /var/lib/cmd_and_ctrl/data/db/cmdctrl.sqlite* /var/lib/cmd_and_ctrl/data/db/cmdctrl.backup.sqlite
   sudo systemctl start cmd-and-ctrl cmd-and-ctrl-backup.timer
   ```

   The server creates an empty database when it boots.
