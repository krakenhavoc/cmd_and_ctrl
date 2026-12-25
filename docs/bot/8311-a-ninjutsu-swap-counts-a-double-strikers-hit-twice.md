# A ninjutsu swap counts a double striker's hit twice (#8311, S75)

`Config.NinjutsuReadsDoubleStrike` (`ninjutsu.go`, in `config_attack.go`; off in
`BaselineConfig` and as `heuristic-without:NinjutsuReadsDoubleStrike`).

**What was wrong.** #6808's `ninjutsuLosesKill` declines a ninjutsu swap that
turns a lethal unblocked attack into one that isn't. It summed `combatPower`, so a
double striker counted once. On data96's seed 9696202, round 10, Sunhome gave
Goldspan Dragon (4/4) double strike, and it attacked a seat on 7 alone, unblocked:
8 damage. The bot read 4, swapped it for Orochi Soul-Reaver (5/5) by ninjutsu
(+3.31), and the seat lived on 2. The swap's damage term had the same gap: it read
Orochi's 5 as one more than Goldspan's "4".

**What it does now.** Both the kill check and the damage term read a double
striker's hit as twice its power (`hitDamage`), on both sides of the swap. In the
9696202 window the bot passes, and Goldspan's 8 kills the seat.

Measured in
[`../bot-measurements/8311-a-ninjutsu-swap-counts-a-double-strikers-hit-twice.md`](../bot-measurements/8311-a-ninjutsu-swap-counts-a-double-strikers-hit-twice.md).
