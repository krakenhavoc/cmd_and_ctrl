# A fateful hour is cast when it keeps the bot alive (#8286, S75)

`Config.FatefulHourSaves` (`fateful_hour.go`, one call in `moves.go`'s
`valueOfCast` before the shield price, one exemption in `eot_draws.go`'s
`holdsDraw`; the field is in `config_saves.go`; off =
`heuristic-without:FatefulHourSaves`). On in `DefaultConfig`, off in
`BaselineConfig`. Courageous Resolve declares `Purpose.CantLoseAtLife` 5 (wire
`cant_lose_at_life`, additive).

**The window.** data95's seed 9595602 (precon T6: `dsc-jump-scare,
lcc-veloci-ramp-tor, m3c-tricky-terrain, mkc-blame-game`, lockstep, rotation,
`--block-grace 0`, turn budget 40) replays on develop `f7b774095` move for move:
round 6, heuristic0's combat damage step, heuristic3 (Pantlaza) at 1 life,
Walking Ballista's last ping on the stack at it and the Ballista, out of
counters, already in the graveyard. Develop passes Courageous Resolve at +0.00
and dies. The branch casts it ("a loss on the stack"). The Ballista in the
graveyard carries `ability_rows` and no `activated_abilities`, so
`stackItemRow` finds no row; `orphanRowLossAtMe` reads the row from the
source's `ability_rows` by its label. The window is the strength position
`fateful-hour-c5b10634-1121-s3` (area `combat`): develop misses it (Pass
priority), the branch passes it.

| run | games | branch wins | share (95% CI) | deals the same both seatings | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:FatefulHourSaves`, two seats each, both seatings, lockstep, rotation, turn budget 40: `dsc-jump-scare, lcc-veloci-ramp-tor, m3c-tricky-terrain, mkc-blame-game`, seeds 8286000–015 | 32 | 16 | 50.0% (33.6–66.4%) | 0 of 16 (16 split) | — |
| the same, `lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor` | 32 | 16 | 50.0% (33.6–66.4%) | 0 of 16 (16 split) | — |
| both tables | 64 | 32 | 50.0% (38.1–61.9%), Elo +0 | 0 of 32 | — |
| `boteval strength --tables curated --seeds 4` vs the pin `7f9090ce8b6f`, develop `f7b774095` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | pairs 5 (4/1) / 7 split | 2665 / 2871 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | pairs 5 (4/1) / 7 split | 2666 / 2871 |

Every head-to-head deal split, with the same mean turns of a win (11.3), so the
switch changed no game in 64: the window needs the deck's one copy in hand at 5
or less life on an opponent's turn with a lethal threat left. The strength
games are identical, and the suite differs only by the new position. The games
were played with `feat/bot-r11-bot127-2` (#8271) applied locally, because
develop's deck loader refuses `dsc-jump-scare`'s Room; that commit is not on
this branch.

**What the games can't show.** Only `lcc-veloci-ramp-tor` holds a fateful hour
of this kind, and the catalog has no other card with the clause (Faith's
Shield's and Break of Day's fateful hours protect permanents, Spell Snuff's
draws). The threat read doesn't see an opponent's burn in hand or a drain
trigger that hasn't fired yet, so the bot may still hold the spell into a
death it can't see coming.
