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

Re-measured by bot238 on develop `f4e4bc1b9` (the first measurement, by
judged59 on `f3af525c1`, is in this file's history).

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-without:KillSinkFirst` on judged59's T1 (m3c-eldrazi-incursion, otc-most-wanted, blc-peace-offering, dsc-death-toll: Captivating Crew) and T4 (dsc-jump-scare, lcc-explorers-of-the-deep, otc-desert-bloom, m3c-graveyard-overdrive: Thassa), both seatings, rotated, lockstep, seeds 7991100–7991115 | 64 | 34 / 64 decided, 53.1% (41.1–64.8), Elo +22, deal pairs 2 / 0 / 30 split (same policy won both seatings: the switch 2, without it 0), 0 draws, 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 7992000`, develop `f4e4bc1b9` then this branch | 48 | develop 30 / 48, 62.5% (48.4–74.8), Elo +89, pairs 8 / 2 / 14; this branch 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 9 / 2 / 13 |
| suite | 2959 | 2765 against develop's 2764 of 2958 (pin 909 on both): the new `judged-a4ea04c8-1580-s2`, which the pin misses. The missed list is otherwise identical. |

The games can't tell the fix from noise: the switch changes few games. It is
kept because it removes a clearly wrong decision, with no regression in the
games or the suite.
