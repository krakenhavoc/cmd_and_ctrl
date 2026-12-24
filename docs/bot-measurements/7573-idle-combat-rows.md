# Power pumps, evasion grants and Tidal Flats where combat is over or absent (#7573, S75)

`Config.IdleCombatRows` (`idle_combat_rows.go`; off is
`heuristic-without:IdleCombatRows`). With nothing of an opponent's on the
stack, a self pump of power alone or a self grant of combat or evasion keywords
(landwalk included) waits for the stack in a postcombat main or end step of any
turn, and a row that declares `needs_attackers` (Tidal Flats, the new
`Purpose.NeedsAttackers`) waits while no creature is in combat. It extends
#7274's `IdleKeywordGrants`.

data56 found it in 42 all-heuristic games on develop `a5a6f1cf6` (seeds
7710000 + 100·t + g, t = 0–6, g = 0–5): Immolating Souleater paid 26 life for
+14/+0 in its own postcombat main (seed 7710005, turn 4), and Souleater, Shore
Snapper's islandwalk and Tidal Flats were activated 150 times where they did
nothing.

All games: four seats, lockstep, rotation, `--block-grace 0`, turn budget 60,
`GOMAXPROCS=1` per process (#7387). Decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened; the `ta11c-*` cube decks (from
`work/tapaudit11-probe`, Standard format removed, deck check bypassed) were built
into the measuring binaries only.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against the switch off, both seatings (develop `a5a6f1cf6` + the change, the first commit's text match for Tidal Flats) | T0 `ta11c-05-wb, ta11c-06-ur, ta11c-07-bg, ta11c-08-wr`; T1 `ta11c-09-ug, ta11c-10-wub, ta11c-11-ubr, ta11c-12-brg`; T3 `dsc-death-toll, ta11c-06-ur, m3c-graveyard-overdrive, ta11c-17-ubg`; T6 `m3c-creative-energy, ta11c-10-wub, dsc-jump-scare, ta11c-15-wbg` | 7715000 + 100·t + 0…15 | 128 | 65 / 63, 50.8% (42.2–59.3), Elo +5; pairs 2 / 1 / 61 split; 0 stalls |
| the decision: data56's 24 games of T0, T1, T3, T6 replayed all-heuristic (the same binary) | as above | 7710000 + 100·t + 0…5 | 24 | the idle activations went from 150 (Souleater 30, Shore Snapper 47, Tidal Flats 73) to 0; 22 games the same winning chair, 16 on the same turn |
| `boteval strength --seeds 8` (curated) against the pin, develop `cb951e9f5` then the branch | the nightly's three | 1000–1007 | 48 | 30 / 48 on both, 62.5% (48.4–74.8), Elo +89, pairs 9 / 3 / 12; every game the same winner on the same turn |

The suite is 2101 / 2554 on both (pin 770), with the same misses. Three of the
head to head's 16-game runs were killed by the out-of-memory killer and rerun
whole. The games cannot tell it from noise: the window is a few decks. It is kept
because it removes a clearly wrong decision, 26 life paid for nothing.

The head to head and the replay ran on the first commit, which matched Tidal
Flats by its text. `TestCardTextRegexesOnlyFall` refuses that, so the branch
declares `needs_attackers` on Tidal Flats instead. The text match was for Tidal
Flats; the curated strength games and the suite above ran on the final branch.
