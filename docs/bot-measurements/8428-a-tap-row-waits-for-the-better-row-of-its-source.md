# A {T} row waits for the better {T} row of its source (#8428, data105)

data105 (#3615, round 11 A) measured `Config.TapRowKeepsHeldTapRow` on develop
`c34b051fa` (roll-up 107). Every run is lockstep with rotation, turn budget 40,
on the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.
See
[`../bot/8428-a-tap-row-waits-for-the-better-row-of-its-source.md`](../bot/8428-a-tap-row-waits-for-the-better-row-of-its-source.md).

| measurement | result |
|---|---|
| the audit's 24 games: four `heuristic` seats, 40 life, `--oracle-text`, `--pressure`, `--block-grace 0`, decision log `all`, six precon tables (two Planechase), seeds 10520100–103 … 10520600–603 | one applied {T} activation while a {T} row of the same source was priced more than 1 higher in the same window: 10520401 r14, Endbringer's ping (+3.90) over its can't-block row (+13.23) |
| the window replayed on the branch | passes: "wait for the main phase: … Endbringer: {C}, {T}: … targeting Drakuseth, Maw of Flames (+13.23)" |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:TapRowKeepsHeldTapRow`, the audit's four non-Planechase tables, seeds 10529000–007, both seatings, 64 games | 32 / 64, 50.0% (38.1–61.9%), Elo +0; deal pairs 0 / 0 / 32 split; 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 10527000–003, turn budget 40, 24 games | branch 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 6 / 1 / 5; develop the same, all 24 games with the same winner, deck and turn |
| strength suite | 2700 / 2906 on both (judged 2303 / 2509; pinned 892), 0 new misses |

The window is rare: 1 in 24 games. The head to head can't tell the two policies
apart, since every deal was split. The fix is kept because it removes a clearly
wrong decision (a ping that throws away a lockdown worth three times as much)
with no regression in the games or the suite.
