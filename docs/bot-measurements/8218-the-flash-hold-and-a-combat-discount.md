# The flash hold and a discount only combat gives (#8218, S75)

`Config.FlashHoldReleasesCombatDiscount` (`flash_combat_discount.go`,
`flashCombatDiscount`; off is
`heuristic-without:FlashHoldReleasesCombatDiscount`). Found by data91
(#3615): 24 all-heuristic four-seat precon games on develop `4b7e45a1b`
(roll-up 90), seeds 9191000 + 100·*t* + *g* (*t* = 1–3, *g* = 0–7),
`--rotate --lockstep --block-grace 0`, turn budget 40, 40 life,
`--oracle-text`, `--pressure`, `GOMAXPROCS=1`, decision log `all`.

## The miss

`holdsFlash` (#6680) holds a flash creature in every instant-speed window
for the end step before the bot's turn. Ancient Stone Idol costs {1} less
for each attacking creature, whoever controls it, so the end step offers it
at its printed {10}. Seed 9191202 (`mkc-blame-game`, seat 3), rounds 10 and
11: at 21 and then 18 life, with 4 of 8 lands untapped, `blc-family-matters`
attacked another seat with six creatures. The Idol was offered at {4} in
declare attackers, declare blockers, combat damage and end of combat,
priced +16.12, and held each time (`hold for an opponent's turn: Cast
Ancient Stone Idol`). After combat it was never on offer again, and the
seat died in round 12 with it in hand.

## The rule

A held flash card is not held when it is offered below its printed mana
cost by exactly the number of creatures attacking, at least two, and the
bot's available mana pays the offered cost but not the printed one. The
bot's view carries no cost modifier, so the count tells a discount per
attacker from a standing one. A first version without the count released
Singer of Swift Rivers in data91's 9191201 replay, on Stonybrook
Banneret's standing {1} off a Merfolk spell with exactly two mana open; with
the count that game replays as before. A discount the bot's mana pays
past keeps the hold, and so does any discount outside combat.

## Measurement

| run | games | result |
|---|---:|---|
| data91's 24 games replayed on the branch | 24 | 23 identical game for game. 9191202 changes at seq 1896: the Idol is cast for {4} in round 10's combat (`dsc-endless-punishment` still wins, on turn 14 instead of 12) |
| head to head, two `heuristic` vs two `heuristic-without:FlashHoldReleasesCombatDiscount`, `mkc-blame-game, mkc-deadly-disguise, mkc-deep-clue-sea, mkc-revenant-recon` (the four precons with the Idol), seeds 9191500–563, both seatings, develop `4b7e45a1b` | 128 | switch on 64 / 128, 50.0% (Wilson 41.5–58.5); on / off / split 0 / 0 / 64; the same deck won both seatings in 62 of 64 deals |
| the same, after the rebase on develop `1440797d8` (roll-up 92) | 128 | switch on 64 / 128, 50.0% (41.5–58.5); on / off / split 0 / 0 / 64; the same deck won both seatings in 62 of 64 deals, 59 on the same turn |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, develop `4b7e45a1b` and the branch, and again after the rebase on develop `1440797d8` | 24 each | identical game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | — | develop `4b7e45a1b` 2630 / 2848, branch 2631 / 2849; develop `1440797d8` 2644 / 2856, branch 2645 / 2857 (the new `judged-57e8bf4e-1896-s3` passes), 0 new misses either time |

**Verdict:** kept. It is noise in games, because the window is rare, and it
removes a clearly wrong decision.
