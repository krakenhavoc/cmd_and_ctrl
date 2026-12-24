# A targeted mana sink waits for the bot's own stack (#7584)

## The change: Config.SinkWaitsOnOwnStack (`sink_own_stack.go`)

#6692's `SinkWaitsForStack` (`sink_stack.go`) holds an untargeted mana
sink while anything is on the stack: the sorcery-speed casts that would
outbid it are not on offer until the stack resolves (CR 117.3b). A
targeted sink was left free, since it may answer the item. An item of
the bot's own needs no answer from it. judged50's
`judged-67550432-1270-s1` (seed 7720405, T4, round 7, dsc-death-toll)
is the result: with only its own Temple of Malady scry on the stack, the
bot paid all 7 mana for Ishkanah, Grafwidow's `{6}{B}` "target opponent
loses 1 life for each Spider you control" with one Spider ("activate,
mana sink last", +2.00). Grist, the Hunger Tide, Cultivate, Guardian
Project and Deluge of Doom were offered again once the scry resolved and
went uncast that turn. With the switch, a targeted sink waits as an
untargeted one does while every stack item is the bot's own.
`TestIshkanahWaitsForTheBotsOwnScry` replays the recorded position with
the switch on (pass) and off (the drain). Two back-outs in
`own_stack_test.go` now turn this switch off too, because they rebuild
the behaviour from before `AbilitiesOnStack`.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:SinkWaitsOnOwnStack`, two seats each, both seatings, rotated, lockstep, `--block-grace 0`, `GOMAXPROCS=1` per process (#7387), on judged50's two Ishkanah tables, T4 (dsc-death-toll, m3c-creative-energy, mkc-deadly-disguise, blc-peace-offering) and T6 (dsc-death-toll, otc-quick-draw, lcc-veloci-ramp-tor, mkc-blame-game) | 7723000–7723015, 7723100–7723115 | 64 | 34 / 64, 53.1% (41.1–64.8), Elo +22; pairs 2 / 0 / 30 split; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, one process per table at `GOMAXPROCS=1`: develop, then this branch (both judged50 switches) | 7724000–7724003 | 48 | develop 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 10 / 3 / 11; this branch 30 / 48, 62.5% (48.4–74.8), Elo +89, pairs 9 / 3 / 12 |
| strength suite, judged50-1 then this branch | | 2579 / 2584 | on `a5a6f1cf6` 2112 → 2113 (pin 776), on `cb951e9f5` 2121 → 2122 (pin 779); only `judged-67550432-1270-s1` changes, and its known-misses file goes |

Against the pin, five games differ and one changes winner: the lcc table,
seed 7724003, unswapped, today's heuristic winning at turn 11 on develop
and the pin at turn 12 here. The judged50-1 build alone plays all 48 the
same as develop, so all five come from this switch. A logged replay of
the lcc and m3c tables shows what the switch held: Thassa, God of the
Sea's "can't be blocked" in the bot's own declare attackers step behind
its attack triggers, Eldrazi Displacer's flicker and Deepfathom Skulker's
evasion in its main phase behind its own triggers. Each was offered
again once the triggers resolved, so the games drift from there. No
held window was a wrong pick.

The games were played on `a5a6f1cf6`, before the rebase onto `cb951e9f5`.

The two deals that the switch won in both seatings are seed 7723003 (T4)
and seed 7723115 (T6), the 2 / 0 above. The games cannot tell the fix from noise.
It is kept because it removes a clearly wrong decision, with no
regression in the games or the suite.
