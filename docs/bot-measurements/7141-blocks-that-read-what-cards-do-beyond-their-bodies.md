# Blocks that read what cards do beyond their bodies (blocks3, #7141, S75)

Two of blocks1's four #7141 windows, each cut down to the issue's facts as
a hand-built `judged` / `block` position, since blocks1's lineups and
decision logs were not kept. `TestBlocks7141Positions` holds each to its
switch.

- **`Config.BlockOwnDamageBonus`** (`block_own_amps.go`, off =
  `heuristic-blockownamps`). t06w12 (seed 141604, round 9, seat 3,
  mkc-blame-game): the bot's Gisela, Blade of Goldnight doubles its
  blockers' damage and halves what the attackers deal it, so its 6/6
  Imperial Hellkite kills the 10/10 Hydra Broodmaster and lives. Gisela's
  `damage_bonus` now also declares `halves_taken`, and the two frozen views holding her gain it additively (checked by stripping it and comparing bytes). Position
  `blocks3-gisela-broodmaster-s0`: with the switch off the Hellkite goes
  on Goreclaw instead.
- **`Config.BlockFreeGangKills`** (`block_free_gang.go`, off =
  `heuristic-blockfreegang`). t13w05 (seed 142308, round 11, seat 3,
  orzhov-aristocrats): with Dictate of Erebos and Teysa Karlov out, the
  bot's tokens die for free, so five of them kill a 5/5 Valgavoth where
  the bot chumped with one. Position `blocks3-dictate-gang-s0` (one Spirit
  already blocking): with the switch off the bot stops there.
  `TestFreeDeathsGangUpOnTheCommander` plays the whole block step.
- In 8 all-heuristic games on the second aristocrats table below (seeds
  171000–171007), the gang fired in one combat, at 71 life. There, Soldier
  tokens under Dictate, Zulaport Cutthroat and Teysa killed Champion of
  Dusk and Sanguinary Priest. Both gangs finished their kills.
- Not changed: t01w03 (Emeria Angel). On a cut-down board, develop
  already kills the Angel rather than the Aspirant, so the miss depends on
  something the issue does not record. t13w07 (Elenda's growth when
  another creature dies) needs that row declared first.

Develop `6d270a474` (roll-up 31). Decks come from the `work/s82-cards`
dump with `s82-cards.json` merged in, and its `reversible_card` printings
flattened to their front face, name included. The first head to head ran
on the dump before that merge and rename, since its decks resolve without
them. Lockstep, rotation, turn budget 60.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockownamps` | mkc-blame-game, mkc-deadly-disguise, mono-red-aggro, otc-most-wanted; mkc-blame-game, mkc-deadly-disguise, otc-desert-bloom, otc-quick-draw (every arena deck with Gisela, Torbran or Angrath's Marauders) | 170000–170015 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 1 / 0, 31 split |
| head to head against `heuristic-blockfreegang` | orzhov-aristocrats, mono-black-aristocrats, selesnya-tokens, dsc-death-toll; orzhov-aristocrats, mono-black-aristocrats, lcc-blood-rites, gruul-counters | 171000–171015 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 0 / 1, 31 split |
| `boteval strength --seeds 8` against the pin, with both | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| the same, develop `6d270a474` | curated | 172000–172007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104 | 9 / 2, 13 split |
| strength suite | | | 1,451 positions | 1248 / 1449 on develop, 1250 / 1451 with both (the two new positions); the pin 528; no new miss | |

All 48 games against the pin had the same winner on both builds, 45 of
them on the same turn. The head to heads are noise, since both windows
are rare. Both changes are kept because each removes a clearly wrong
decision with no regression in games or the suite.
