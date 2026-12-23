# Free blocks, death triggers and the focus by damage (#6608, #6609, S75)

Round 6 of the attack area: `Config.AttackFreeBlocks`,
`Config.AttackDeathTriggers`, `Config.AttackTokenTrades`,
`Config.AttritionOpenSeats` (see
[bot.md](../bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75))
and `Config.FocusByDamage` (see
[bot.md](../bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)).
All runs: develop `3b2996c94` plus the change, `boteval strength`,
curated tables, four seats, `--rotate --lockstep`, turn budget 60, 144
games each, 2026-12-16 UTC, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened to their front face. Wilson 95%
intervals over decided games; no stalls, no draws.

| run | seeds | result |
|---|---|---|
| head to head, all five on against all five off (`heuristic-noround6attacks`) | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 16 deals (9 current, 7 baseline), 56 split |
| against `heuristic-flatfocus` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); both seatings in 1 deal (0 / 1) |
| against `heuristic-nofreeblocks` | 2000–2023 | 69 / 75, 47.9% (39.9–56.0), Elo −14 (−71 to +42); both seatings in 13 deals (5 / 8) |
| against `heuristic-nodeathattacks` | 2000–2023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56); both seatings in 2 deals (1 / 1) |
| against `heuristic-notokentrades` | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); both seatings in 1 deal (0 / 1) |
| against `heuristic-attritionfocus` | 2000–2023 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86); both seatings in 10 deals (8 / 2) |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81); both seatings in 23 deals (14 current, 9 pinned) |

**Suite.** 325 of 355 (develop 323), the pin 222; no position that
passed on develop misses. `judged-7e6d0215-503-s2` (Goreclaw at the open
seat, `AttritionOpenSeats`) and `judged-7326cb51-1337-s0` (Midnight
Reaper, not Teysa into four bodies: `AttackFreeBlocks` and
`AttackDeathTriggers` together) now pass, and their known-miss lines are
gone. `AttackTokenTrades` keeps `judged-ebe19919-966-s0` passing: with
the death triggers alone, Zulaport Cutthroat's death drained enough
through Blood Artist and Teysa that a Soldier token's trade looked
unprofitable to the defender, and the engine attacked. `FocusByDamage`
changes no suite position. `judged-df04bd5c-692-s1` still misses: with
the focus bonus sized, a Goblin's poke at the focus seat is worth +0.58
(0.45 damage at the seat's threat, 0.25 focus, less 0.12 at home)
against a 0.25 bar, so the Goblin would attack even with no focus bonus
at all. What keeps it home is the crack-back's price of the pumped
Hydra's 8 poison at 31 life, not the focus bonus.

The games are noise, as every single pass has been. The changes are kept
for the judged mistakes they remove, with no regression in games or
suite.
