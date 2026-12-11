# Open-issue audit, 2026-12-11

Read-only audit of every open issue on `krakenhavoc/cmd_and_ctrl` against
`origin/develop` at `ba5772442`, its docs and the merged PRs. Nothing was closed,
commented on or edited. `gh issue list --state open` returned the same 26 issues as
the task list, with no extras. No Go tests were run.

Verdicts: **CLOSE** (all asked for is done), **CLOSE-OBSOLETE** (superseded),
**PARTIAL** (some done, some left), **OPEN-BLOCKED** (needs an owner decision, infra
access or external data), **OPEN-WORK** (an agent can do the next slice).

"Luke" below means the owner or maintainer: the person with admin on the repo, the
VMs, the Discord app and the secrets. Two notes on how this audit was done:

- This session's proxy refuses `actions/runners`, `actions/variables` and
  `actions/permissions`, and refuses `api.scryfall.com`.
- Local `origin/develop` history is grafted at 2026-11-25 (`3c0a8e53c`). Older
  evidence therefore comes from merged PRs found through the search API, not from
  `git log`.

## Summary

| # | Title | Verdict | One-line reason |
|---|---|---|---|
| 6537 | Zekes, Acid Rock Fan: build once Scryfall publishes its P/T | OPEN-BLOCKED | External data: Scryfall P/T was "?" on 12-10. I couldn't re-check (the proxy blocks Scryfall), and the card isn't in the catalog. |
| 6536 | Log Flume: fan a target clause out to every creature in a log | OPEN-WORK | Tier 3 engine contract, deferred by the owner. Branch `feat/s82-gap12-log-flume` is unmerged. |
| 6532 | promotion-issue-close and dependabot-retarget fail at startup | OPEN-BLOCKED | Only `pull_request_target` runs fail; the reason is visible only to an admin (Luke). An agent fallback is possible (below). |
| 4827 | Turn on the merge queue for develop | OPEN-BLOCKED | The `develop: require CI` ruleset still has no `merge_queue` rule. It's a repo-admin setting (Luke). |
| 4734 | Smart auto-pass stops at every window for a held free instant / outlet | OPEN-WORK | Slices 2–5, 7 and 9 merged. Slice 6 is in open PR #6528, which leaves 792 cards undeclared. Slice 8 (arena) hasn't started. |
| 4728 | [in-app] Redo attack/block signaling | OPEN-BLOCKED | Rendering bug fixed (#4813). The owner needs to pick mockup A, B or C (branch `design/4728-combat-arrows`). |
| 4650 | S80 — Table effects tracker | CLOSE | All 19 checklist items closed, including #4868 (11-23). Only the owner's play-test of the exit criteria remains. |
| 4648 | S78 — Launch week tracker | CLOSE | 20 of 22 items closed and exit criteria 1–5 met. #4327 and #4728 are owner design questions to move to the Backlog. |
| 4399 | Epic: table effects (ADR 0209) | CLOSE | All 5 children closed 10-28, and every S80 follow-up is closed. It was kept open only as the umbrella for #4650. |
| 4327 | [in-app] Intent to attack | OPEN-BLOCKED | Staged-attack lines shipped (#4817, #4816). A colour per player waits on the owner choosing (a)/(b)/(c). |
| 3617 | S77 — Discord and social tracker | PARTIAL | Exit criteria 1–3 met in code. #3312 can close; #3313, #3321 and #3325 have slices or live checks left. |
| 3615 | S75 — Agents at the table tracker | PARTIAL | Every item is closed except #4734. Exit criterion 1 is met (`mcpseat-v0.1.0-rc.2`); criteria 2–4 have no recorded check. |
| 3556 | Trigger order: footprints for Uro's sacrifice and inert-token choice | OPEN-BLOCKED | Owner decision (option 1: a filter-aware landfall reactor plus an ADR 0018 amendment) not recorded. `reactorLocked` still matches by event kind only. |
| 3517 | ops: deploy-credential host hardening and beta rehearsals | OPEN-BLOCKED | Every item is a host, HomeLab, runner or prod check that only Luke can do. Nothing is recorded as done. |
| 3493 | File in-app reports as a GitHub App bot | OPEN-BLOCKED | Code (#3589) and App are live, and prod reports are bot-authored. Luke still has to revoke the PAT and remove the dead env line on both hosts. |
| 3431 | Soft-launch post sign-off and the VM decision | OPEN-BLOCKED | Drafts and channel fixes are done. The post went out around 10-30 per the S78 tracker, but no record here. The VM-size decision is still Luke's. |
| 3325 | Discord mod tools: approve buttons, ban sync, mod log | OPEN-BLOCKED | All code merged (#3969, #4550, #3968 closed). What's left is Luke's Discord setup and a live check of ban sync on prod. |
| 3321 | Scheduled games as Discord Scheduled Events | OPEN-WORK | ADR 0215 accepted and slice 2 merged (#5264). Slices 3–9 are not built; slice 3 (site UI, tier 2) is next. |
| 3313 | Friends and recently played with, with live presence | PARTIAL | ADR 0213 accepted, slices 2 and 3 plus blocks merged (#5118, #5120, #5173). Slices 4–7 (presence, in-app invites, Discord status, friend link) are not built. |
| 3312 | ADR: C2 as a Discord Activity | CLOSE | The deliverable was "an ADR plus a slicing plan". ADR 0214 is merged as Accepted (#4665), with owner decisions recorded 10-30. |
| 3059 | Model bot seat plays far below the heuristic (58–2) | OPEN-BLOCKED | "Done when the owner picks which idea to take on" has no recorded pick. It also needs the owner's model host. |
| 3038 | Wait for a clean restore point before restarting prod | OPEN-BLOCKED | Waits on #3037's prod baseline and an owner build/no-build call. |
| 3037 | Measure what a prod deploy costs a live table | OPEN-BLOCKED | Instrumentation merged (#3891). Luke needs to read prod Grafana "Deploy cost" and post a baseline. |
| 837 | Bot decision harness and eval loop (ADR 0052) | PARTIAL | PRs 0.5, 1, 2 and 3 are merged (#839, #842, #850, #849), and JSON-schema output exists via #2196. PRs 4, 5 and 7–10 have not started, and runs need the owner's model host. |
| 735 | Measure per-game model spend for assisted/strong tiers | OPEN-BLOCKED | Measurement path merged (#1068), with a spend cap via #3099/#3519. The keyed run needs an API key and the owner's approval of the cost. |
| 598 | S12 deploy follow-ups | PARTIAL | Items 2 (repo half), 3 and 4 are done (ADR 0181 deploy key). Item 1 (pin host IPs) and item 2's HomeLab half need HomeLab access (Luke). |

**Closable now: 4 issues.** #4650, #4648, #4399 and #3312. Before closing #4648, move #4327 and #4728 to the Backlog.

**Needs Luke (prod, VM, secrets, admin or Discord):** #6532, #4827, #3517, #3493, #3431, #3325
(live check), #3037, #3038, #735 (API key), #598 (HomeLab), #837 and #3059 (model host).

---

## #6537 — Zekes, Acid Rock Fan: build once Scryfall publishes its power and toughness

**Verdict: OPEN-BLOCKED (external data)**

- The issue was filed 12-11, when #6479 (S82 GAP6) closed. On 2026-12-10 Scryfall's P/T was "?".
- No catalog row exists: `git grep -i zekes` on `server/internal/cards` finds nothing.
- I couldn't re-check Scryfall: this session's proxy refuses `api.scryfall.com`.
- **Next:** once Scryfall shows real P/T, build it Full as one tier-1/2 card. It needs two things:
  - an emerge grant to sea-monster spells (Kraken, Leviathan, Octopus, Serpent, Whale);
  - an "if it was cast for its emerge cost" ETB intervening-if.
- First check whether a "cast for emerge" marker already exists. If it does, this is tier 1; if not, tier 2.

## #6536 — Log Flume: fan a target clause's effect out to every creature in a log

**Verdict: OPEN-WORK (tier 3, deferred by the owner)**

- Branch `feat/s82-gap12-log-flume` exists on the remote (`f8004a1bd`) and is not merged. The card isn't in the catalog; its oracle id appears only in `banned_restricted_history.json`.
- The owner answered Q37 (2026-12-10) and chose to leave the card out rather than ship it with a caveat.
- **What remains:** a contract that a target clause's effect applies to every ref answering its slot. That means migrating about 3,100 positional readers (`item.Targets[0]`, `FirstLegalTarget`, …), then building Log Flume Full.
- **Next slice:** an ADR for the "target fans out" contract. Then a mechanical migration of positional readers in batches, starting with the generic data-only target shapes. This takes several cloud routines and roll-ups.

## #6532 — main-promotion-issue-close and dependabot-retarget fail at startup since 2026-12-03

**Verdict: OPEN-BLOCKED (repo admin: Luke)**

Evidence collected (read-only):

- `main-promotion-issue-close.yml` (workflow 366429946) runs:
  - `startup_failure` on 12-03 (47186891440), 12-05 (47578524613) and 12-10 (48645287660);
  - `success` on 11-28, 12-01 and 12-02 (46931817751).
- `dependabot-retarget.yml` has 2 `startup_failure` runs since 12-03.
- Neither file has changed on `main` since `4de5f5b96` (2026-10-30). The `3c0a8e53c` entry on develop is the history graft, not an edit.
- Since 12-03, every other workflow on `ubuntu-latest` succeeds: uptime, issue-triage, promotion-guard, mcpseat-release and CI on `pull_request`. **Only the two `pull_request_target` workflows fail.** So the cause is something specific to `pull_request_target` or its token: an Actions policy, a fork/approval setting, or a workflow-permissions setting changed around 12-02/03.
- The runs API gives no reason, and the proxy refuses `actions/permissions`. An admin has to open the run page.

**Luke:** open one failed run's page, read the startup error, and fix the setting.

**Agent fallback (tier 2), if the setting can't be restored:** move the promotion closeout off `pull_request_target`.

- Trigger it on `push` to `main` and find the merged promotion PR via `GET /commits/{sha}/pulls`. Keep `issues: write` on `GITHUB_TOKEN`.
- `dependabot-retarget` needs `pull_request_target` for Dependabot's token, so it has no easy alternative.

**Workaround in the meantime:** close issues by hand after each promotion, as was done for #6530.

## #4827 — Turn on the merge queue for develop

**Verdict: OPEN-BLOCKED (repo admin: Luke)**

- Ruleset 23499573 `develop: require CI` today has the rules `deletion, non_fast_forward, pull_request, required_status_checks`. It has no `merge_queue`.
- `ci-cd.yml:54` already has the `merge_group:` trigger, so no code change is needed.
- **Luke:** Settings → Rules → `develop: require CI` → Require merge queue. Use squash merge with the required check `cmdctrl-ci`.

## #4734 — Smart auto-pass stops at every window when a free instant or sacrifice outlet is held

**Verdict: OPEN-WORK (tier 1–2 batches, plus tier 3 for slice 8)**

**Done (merged into develop):**

| Slice | PR |
|---|---|
| ADR 0009 amendment | #4771 |
| Slice 2: server `answers_now` | #4774 |
| Slice 3: browser | #4776 |
| Slice 4: seat | #4777 |
| Slice 5: curated decks | #4773 |
| Slice 9: `graveyard` kind | #4778 |
| Own beginning of combat | #4781 |
| Stack threat checks | #4829 |
| Slice 7: targeted rows | #5147, #5997 |
| Slice 6 batches | #5997, #6466 (12-02) |

**Remaining:**

1. **Slice 6:** open PR #6528 (12-10, branch `claude/funny-heisenberg-k5cr7j`) declares 3,800 more instant-speed cards. It leaves 792 undeclared (726 instants, 66 flash cards). Its last test-plan box (a spot-check of judgement calls, e.g. Sudden Spoiling, Illusionist's Gambit) is unticked. Next: review and merge #6528, then batch the last 792 (tier 1).
2. **Slice 8, the arena measurement:** not started. No replay harness puts arena windows through `autopassDecision` or `smartPassApplies`. It needs a bigger machine for eight four-seat games (tier 3).
3. **Slice 7:** optional further targeted rows.

## #4728 — [in-app] Redo attack/block signaling

**Verdict: OPEN-BLOCKED (owner design decision)**

- **Done:** the rendering bug in the board picture (solid black arrows), fixed by PR #4813 (merged 11-03, `80796dbb8`).
- **Remaining:** the visual redesign. Three mockups are on branch `design/4728-combat-arrows` (comment of 11-23):
  - A: intercept arcs (recommended, tier 2, in `board/CombatArrows.svelte`, `lib/combatBeats.ts`, a `--casing` token and the render tests);
  - B: combat tags (tier 3);
  - C: numbered threads (tier 2–3).
- No owner pick is recorded. Once picked, an agent can build A at tier 2.

## #4650 — S80 — Table effects: a cue for every common moment

**Verdict: CLOSE**

- All 18 original checklist items are ticked and closed.
- The item added 11-19, #4868 (fx preview harness), closed 2026-11-23.
- The 2026-11-11 audit (#5690) already found only the tracker and the epic open in the milestone.
- The exit criteria are play-test checks on cmd-dev. Nothing in the repo records them, so the owner may want to confirm before closing. No build work remains.

## #4648 — S78 — Launch week: player reports, flakes and first-game polish

**Verdict: CLOSE (after moving two owner-decision issues to the Backlog)**

**Every checklist item except two is closed:**

| Item | Closed |
|---|---|
| #4326 | 11-03 (PR #4816) |
| #4430 | 11-03 |
| #4537 | 11-03 |
| #4103 | 11-03 |
| #4254 | 11-03 |
| #4477 | 11-03 |
| #4716 | 10-31 |
| #4725 | 11-06 (PR #5149) |
| #4767 | 11-03 |
| #4763 | 11-03 |
| #4764 | 11-03 |
| #4709 | 11-03 |
| #4711 | 11-04 |
| #4661 | 10-31 |

The items already ticked are closed too.

**Exit criteria:**

1. Staging several attackers with one click, with lines shown: #4816 and #4817.
2. "Up to one" target skipped: #4497 and #4767.
3. 1280×720 panel: #4537.
4. Flakes: #4254 and #4477 closed.
5. Reports triaged: yes.

**Open:** #4327 (colour per player) and #4728 (arrow redesign). Both are owner design questions, beyond S78's exit criteria. Move them to the Backlog, then close the tracker.

## #4399 — Epic: table effects (ADR 0209)

**Verdict: CLOSE**

- All five children (#4394–#4398) closed on 2026-10-28.
- The epic was kept open only as the umbrella for the S80 follow-ups (owner comment, 10-30), and every one of those is now closed (see #4650).
- One leftover from #4398, shipping planeswalker voice lines, was "waits on Luke" in the body. If it is still wanted, it belongs in a small issue of its own, not in this epic.

## #4327 — [in-app] Intent to attack

**Verdict: OPEN-BLOCKED (owner design decision)**

- **Done:** dashed staged-attack lines before the declaration (PR #4817, `4922b7b13`), and multi-select staging (#4816).
- **Remaining:** a colour per player. The options are:
  - (a) an `--attack` line with a seat-colour cap (recommended, tier 2 in `CombatArrows`);
  - (b) a seat-colour casing;
  - (c) seat-colour lines, which needs a DESIGN.md change.
- No owner answer is recorded. Option (c) needs DESIGN.md §2 amended.
- This overlaps with #4728's redesign, so it's worth deciding both together.

## #3617 — S77 — Discord and social: voice, friends, mod tools and events

**Verdict: PARTIAL**

**Checklist:**

| Item | State |
|---|---|
| #3311, #3327, #3326, #3324 | closed |
| #3323 Linked Roles | closed 11-07 (PR #5231) |
| #3312 | can close (see below) |
| #3313 | slices 4–7 left |
| #3321 | slices 3–9 left |
| #3325 | Luke's live check left |

**Exit criteria:**

1. "Off when settings unset": holds for the shipped parts (ban sync behind `CMDCTRL_DISCORD_BAN_SYNC`; mod log and access requests behind their channel ids).
2. "A mod can approve from Discord, and a report's thread hears when its issue closes": built (#3969, #3327).
3. "Activity ADR accepted or rejected": ADR 0214 is Accepted.

The tracker's exit criteria are met in code. What remains is feature slices that have outgrown the sprint. Close the tracker and move #3313, #3321 and #3325 to the Backlog, or keep it open; that's the owner's call.

## #3615 — S75 — Agents at the table: a current seat, quieter turns, sharper bots

**Verdict: PARTIAL**

- **Done:**
  - #3611 closed 11-23, and the release `mcpseat-v0.1.0-rc.2` was published 11-23 (exit criterion 1).
  - #4991 closed as not planned.
  - Every other item is closed.
- **Remaining:**
  - #4734 (open; PR #6528 pending).
  - Exit criteria 2–4 (a four-agent game on cmd-dev, board text, an arena eval) have no recorded check. Criterion 4 overlaps with #4734 slice 8.
- **Next:** merge #6528, then run the arena check (#4734 slice 8). This is the active S75 work that S82 PRs keep citing.

## #3556 — Trigger order: footprints for Uro's sacrifice and a choice between inert tokens

**Verdict: OPEN-BLOCKED (owner decision)**

- 10-14: the step was built locally (`CreateOneOfTokens`) but removes no prompt, because `reactorLocked` reads `Watches` by event kind only.
- Recommendation (10-16): option 1, a filter-aware reactor for landfall, with an ADR 0018 amendment. No decision is recorded.
- The code is unchanged: `server/internal/game/trigger_independence.go:1560` `reactorLocked` still matches on `emits[k]` only, and there is no landfall marker or `CreateOneOfTokens` on develop.
- Uro keeps prompting either way.
- Once the owner says yes: tier 3, since it is an ADR 0018 amendment and a reactor change.

## #3517 — ops: finish the deploy-credential host hardening and beta rehearsals

**Verdict: OPEN-BLOCKED (Luke: hosts, HomeLab, runners, prod)**

Nothing is ticked, and every item needs access an agent doesn't have:

- deregister runners `gunner-2..7` (the proxy refuses `actions/runners`, so I couldn't check);
- narrow `krkn` sudoers;
- HomeLab#127;
- PAT rotation;
- the Discord sign-in check;
- the census-publish deploy key;
- `CMDCTRL_IDENTITY_KEY`;
- the dev restore rehearsal;
- the prod rollback rehearsal.

The repo side is done: ADR 0181 and `scripts/load-deploy-key.sh` in `ci-cd.yml:1344-1347`. Note that the 12-02 terraform rebuild mentioned in #6532 may have changed the runner and host state, so re-check against today's hosts.

## #3493 — File in-app reports as a GitHub App bot instead of a PAT

**Verdict: OPEN-BLOCKED (Luke)**

- **Done:** code (#3589, merged 10-14). The App `cmd-ctrl-reports[bot]` is live on both hosts. Prod reports are bot-authored (#4725 and #4728, both 10-30). The `CMDCTRL_GITHUB_TOKEN` secret is deleted.
- **Remaining (Luke only):** revoke the old PAT on GitHub, and delete the dead `CMDCTRL_GITHUB_TOKEN` line from `/etc/cmd_and_ctrl/env` on both hosts. Then close.

## #3431 — Soft-launch post sign-off and the VM decision before a wide post

**Verdict: OPEN-BLOCKED (owner)**

- **Done:** drafts A–D and the claims table (10-29), and the channel-name fixes (#4542, #4546). The owner read the r/EDH rules and set a post date of 2026-10-30; S78's tracker calls 10-30 "the soft-launch day (#3431)".
- **Not recorded:** confirmation that the post went up, the Discord setup steps 1–7 from the 10-29 comment, and the VM-size decision.
- `docs/environments.md:503` still says prod is 2 vCPU / 4 GB, and the capacity section still holds the 2026-10-11 measurement.
- **Luke:** confirm the post went up. Before any wide post, decide the VM size from real concurrency. If the host changes, an agent can re-run `scripts/loadtest.mjs` and update the cap and the Capacity section.

## #3325 — Discord mod tools: approve buttons, ban sync and a mod log

**Verdict: OPEN-BLOCKED (Luke: Discord setup and a live prod check)**

- **Done:**
  - mod log and Approve/Decline buttons: #3969 (`a86cf407`);
  - CD provisioning: #3968, closed;
  - ban sync, per the owner's 10-29 decision (option 1): #4550 (`fdbd0004`), behind `CMDCTRL_DISCORD_BAN_SYNC=1`.
- **Remaining (Luke):**
  1. Turn on the Server Members intent in the Developer Portal.
  2. Give the bot's role View Audit Log and Manage Roles, above Elder Dragon Highlander.
  3. Create `#mod-log` and set the channel-id variables.
  4. Set `CMDCTRL_DISCORD_BAN_SYNC=1` and deploy.
  5. Check that `journalctl -u cmd-and-ctrl-bot` shows "ban sync on" and no 4014.

No code work remains.

## #3321 — Scheduled games as Discord Scheduled Events with RSVP seats

**Verdict: OPEN-WORK**

- **Done:**
  - ADR 0215 Accepted (#4695, 10-30; the owner accepted all 16 recommendations).
  - Slice 2, the server-side scheduled tables and site RSVPs (#5264, 11-06): migration `0034_scheduled_tables.sql`, and the `/scheduled` routes in `server/internal/lobby/http.go:984-989`.
- **Remaining:** slices 3–9 of ADR 0215's slice table. The client has no scheduling UI (no scheduled route or component under `client/src`), and nothing implements `discord_event_id` or Discord events.
- **Next slice:** slice 3, the site (tier 2, Sonnet per the ADR):
  - "Schedule a table", the Scheduled section, and the scheduled table's page (Reserve, Leave, Take your seat, and the host's list);
  - labels in `lib/labels.ts`, e2e, and screenshots at 1440 and 820 px.
- **Then:**
  - slice 4, the Discord event (tier 2). It needs Luke to re-authorize the bot with Manage Events.
  - slice 6, reminders (tier 2).

## #3313 — Friends and recently played with, with live presence

**Verdict: PARTIAL**

- **Done:**
  - ADR 0213 Accepted (#4662);
  - slice 2, Played with plus invite (#5118);
  - slice 3, friends and blocks (#5120);
  - blocks keep people out of the blocker's tables (#5173);
  - the e2e stub fix (#5964).
- On develop that is `server/internal/lobby/friends_http.go`, `blocks*.go`, `personal_blocks.go`, `tablemates.go`, `client/src/routes/Friends.svelte` and `client/src/lib/friends.ts`.
- **Remaining:**
  - slice 4, presence on C2: no heartbeat or presence states in `GET /me/friends`;
  - slice 5, in-app invites and "friends join or watch": no `/invites/friend` and no `games.friends_join`;
  - slice 6, Discord status: needs Luke to turn on the Presence intent;
  - slice 7 (optional), friend link and `/c2-friend`.
- **Next:** slice 4 (tier 3, Opus per the ADR). It touches the lobby poll, the presence fields, chips, the privacy page "What your friends see" and `lib/privacy.ts`. The issue's literal deliverable ("an ADR plus a slicing plan") is met, so the owner could also close it and file one issue per remaining slice.

## #3312 — ADR: CMD & CTRL as a Discord Activity inside the voice channel

**Verdict: CLOSE**

- The issue asks for "an ADR plus a slicing plan. No production code until the owner accepts it."
- ADR 0214 (`docs/decisions/0214-cmd-and-ctrl-as-a-discord-activity.md`) is merged (#4665, 10-30) with **Status: Accepted**. It records the owner's decisions of 2026-10-30 on all 14 questions and has a phased plan (Phase 0 spike, then phases 1–2).
- Building is a separate track and blocked on Luke creating the dev Discord app (ADR 0214 line 5). File it as its own issue if wanted.
- This also satisfies S77 exit criterion 3.

## #3059 — Model bot seat plays far below the heuristic (58–2)

**Verdict: OPEN-BLOCKED (owner decision and model host)**

- "Done when the owner picks which of these to take on." No pick is recorded, and the issue has no comments.
- The four ideas (filter mana taps, settle land drops in Layer A, an all-cards-visible experiment, wider evaluation) each need `boteval arena` runs on the owner's model host (`~/arena-runs/` lives on the workstation).
- Model tiers are labelled experimental (#3472).
- If the owner picks idea 1 or 2, they are tier 2 code changes in `aiseat`. Measuring them still needs the host.

## #3038 — Wait for a clean restore point before restarting prod on deploy

**Verdict: OPEN-BLOCKED (owner decision, depends on #3037)**

- Nothing is built: no `deploy-readiness` route or CD step on develop.
- The owner's parked recommendation is to build it only if #3037 shows prod deploys rewind tables, and otherwise close it as not needed.
- If it's a go, it's tier 2: the admin readiness endpoint over `Room.ShutdownReport()`, then the CD poll with a 5-minute bound and a force input.

## #3037 — Measure what a prod deploy costs a live table (boot time and rewinds)

**Verdict: OPEN-BLOCKED (Luke: prod Grafana)**

- **Done:** instrumentation (#3891). That covers `cmdctrl_boot_ready_seconds`, the phase, rewind and first-frame histograms, the shutdown record, and the Grafana "Deploy cost" row. It's documented in `docs/environments.md`.
- **Remaining:**
  - post one prod baseline (boot seconds, rooms rewound, first-frame latency) from the "Deploy cost" row, env=prod;
  - decide #3038.
- An agent can't reach prod monitoring. The client-side close-1001-to-snapshot gap is unmeasured; the server first-frame metric stands in for it.

## #837 — Bot decision harness and eval loop for the local model (ADR 0052)

**Verdict: PARTIAL**

- **Done:**
  - ADR 0052 (#840);
  - PR 0.5, `reasoning_effort` (#839);
  - PR 1, decision trace, log and probe (#842);
  - PR 2, position suite (#850; unticked in the body but merged);
  - PR 3, headless arena (#849; unticked but merged);
  - #3058, the probe checks truncation against the server context.
- JSON-schema output now exists (`server/internal/aiseat/model/openai.go:333,390`, from #2196/#2212). It covers part of PR 6's "JSON-schema output"; the bounded `analysis` scratchpad and the length retry are not verified.
- **Not started:**
  - PR 4: temperature, seed, usage and stop reason per record, and a context guard;
  - PR 5: oracle glossary;
  - PR 7: combat framing, `HintMode`;
  - PR 8: recent events;
  - PR 9: think budgets adjustable at the table;
  - PR 10: combat escalation.
- Each PR has to carry suite and arena numbers from the owner's model host. **Partly blocked:** an agent can write PR 4 or PR 8 (tier 2–3), but can't produce the required arena numbers without the host. Related: #3059.

## #735 — Measure per-game model spend for the assisted/strong bot tiers

**Verdict: OPEN-BLOCKED (Luke: API key and cost approval)**

- **Done:**
  - the measurement path (#1068: `aiseat.GameSpend`, the admin log line, the decision-log `spend` record);
  - documented in `docs/bot.md:2889` "Per-game model spend (#735)";
  - since then, a hosted-spend cap and kill switch (#3099) and a per-model budget weighting (#3519). Those partly answer the "per-game budget cap" question.
- **Remaining:** run representative `assisted` and `strong` games against a keyed endpoint, then write the numbers into ADR 0033 §5 and `docs/bot.md`. This needs a key and the owner's approval of the cost.

## #598 — S12 deploy follow-ups: pin the hosts, bound the restarts, watch /healthz, make the runner stateless

**Verdict: PARTIAL (rest blocked on Luke and HomeLab)**

**Done:**

- Item 2, the repo half: `deploy/cmd-and-ctrl-bot.service` has `StartLimitIntervalSec=600` and `StartLimitBurst=10` (2026-10-05 audit).
- Item 3: the off-node uptime watcher (`.github/workflows/uptime.yml`, #2283, #2291) and the alerts and dashboards (ADR 0123).
- Item 4, the stateless runner: done since the 10-05 audit.
  - ADR 0181 (#3335) moved CD to an environment-scoped `CMDCTRL_DEPLOY_SSH_KEY` secret.
  - `ci-cd.yml:1344-1347` loads it through `scripts/load-deploy-key.sh` into ssh-agent instead of reading the runner's `~/.ssh`.
  - Host keys are pinned via `CMDCTRL_HOST_KEY`.

**Remaining (Luke, HomeLab):**

- Item 1: pin `CMDCTRL_HOST` and `CMDCTRL_DEV_HOST` with a DHCP reservation or a hostname. It is unverifiable from here, and the 12-02 terraform rebuild is the moment to check.
- Item 2's HomeLab half: the restart bound on the server unit written by cloud-init.

The repo has no work left on this issue.
