# An overload card keeps its single-target mode on its own bar (#8438, bot165)

bot165 (#3615, round 11 A) measured `Config.KeepOverloadAnswers`. Every run
is lockstep with rotation, turn budget 40, on the `work/s82-cards` dump with
its `reversible_card` printings flattened. See
[`../bot/8438-an-overload-card-keeps-its-own-bar.md`](../bot/8438-an-overload-card-keeps-its-own-bar.md).

| measurement | result |
|---|---|
| the audit's 16 games on develop `c34b051fa`, four `heuristic` seats, `--oracle-text`, decision log `all`, four tables (seeds 165000–003, 165100–103 ×3) | 3,964 windows that offered a targeted move, re-decided with the switch on and off: 2 differ, both the cause. 165101 (atraxa set) T2: Cyclonic Rift at Sol Ring → pass. 165101 (izzet set) T2: Vandalblast at Palladium Myr → Firebrand Archer |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:KeepOverloadAnswers`, on `c34b051fa`, tables `esper-control, izzet-spellslinger, orzhov-aristocrats, mono-red-aggro` and `mono-blue-artifacts, gruul-counters, esper-control, izzet-spellslinger`, seeds 165300–307, both seatings, 32 games | 16 / 32, 50.0% (33.6–66.4%), Elo +0, deal pairs 0 / 0 / 16 split, 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 165500–503, turn budget 40, 24 games | the branch (`25f32f837`, with #8438 and #8444) 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 7 / 2 / 3 split; develop `0479cee5e` on the same deals the same: the same winning side in all 24 games, 22 identical move for move |
| strength suite | 2700 / 2906 on the branch and on develop (pinned 892), 0 new misses |

The case is rare (2 windows in 3,964), and the head to head can't separate
the policies: every deal was split. The fix is kept because it removes a
clearly wrong decision, the deck's one-sided sweep spent on a turn-2 mana
rock, with no game or suite regression.
