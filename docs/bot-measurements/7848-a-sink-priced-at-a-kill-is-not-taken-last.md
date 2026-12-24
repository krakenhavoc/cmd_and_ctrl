# A sink priced at a kill is not taken last (#7848, S75)

`Config.KillSinkFirst` (`kill_sink.go`; off = `heuristic-without:KillSinkFirst`).
`SinkManaLast` (#4559) took a repeatable mana-only activation only when no
other move cleared its bar. Thassa, God of the Sea's `{1}{U}` unblockable on a
lethal Hakbal (+50.00) then lost to a Genesis Hydra (+5.01) that spent all six
lands (`judged-a4ea04c8-1580-s2`, judged59). Captivating Crew's `{3}{R}` steal
(25 to 80) waited behind a Swamp, an Arcane Signet and a Harrow. With the switch
on, a sink priced at `LethalBonus` or more is weighed against the casts: it is in
`best`, which a plan of casts must beat, and it is `take` when it is the
window's best move. The stack and upkeep waits still hold it.

`TestThassasKillIsNotASinkTakenLast` (`internal/aiseat/suite`) fails with the
switch off. `TestKillSinkReadsOnlyAKillPrice` shows that a sink below
`LethalBonus` is still taken last.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:KillSinkFirst` on judged59's T1 (m3c-eldrazi-incursion, otc-most-wanted, blc-peace-offering, dsc-death-toll: Captivating Crew) and T4 (dsc-jump-scare, lcc-explorers-of-the-deep, otc-desert-bloom, m3c-graveyard-overdrive: Thassa), both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 7991100–7991115 and 7991400–7991415 | 64 | 31 / 62 decided, 50.0% (37.9–62.1), Elo +0, deal pairs 0 / 0 / 32 split (the same deck won both seatings of every deal), 2 draws, 0 stalls. The switch changed 3 games, all on T4. In two of them (7991407, 7991408) lcc-explorers-of-the-deep, held by the switch, won a turn sooner. |
| `boteval strength --tables precon --seeds 4 --seed 7992000 --parallel 2` (`GOMAXPROCS=2`), develop `f3af525c1` then this branch | 48 | develop 34 / 48, 70.8% (56.8–81.8), Elo +154, pairs 11 / 1 / 12; this branch 35 / 48, 72.9% (59.0–83.4), Elo +172, pairs 12 / 1 / 11. One game changed: seed 7992000 on the dsc table, won by the pin on turn 9 on develop and by today's heuristic on turn 10 here. |
| suite | 2755 | 2366 against develop's 2365 of 2754 (pin 821 on both): the new `judged-a4ea04c8-1580-s2`, which the pin misses. No other position changes. |

The games can't tell the fix from noise: the switch changes few games. It is
kept because it removes a clearly wrong decision, with no regression in the
games or the suite.
