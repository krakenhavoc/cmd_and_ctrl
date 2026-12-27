# A Two-Headed Giant teammate joins the attack (#8618, judged101)

judged101 (#3615, round 11 A) found this by judging team attacks at Two-Headed
Giant tables. It's an engine fix, so it changes the game for both teams
alike, and a switch-on/switch-off head to head can't measure it. The numbers
below are the same seeds before and after.

Every run used lockstep, rotation, `--block-grace 0`, turn budget 40,
`--oracle-text` and `GOMAXPROCS=1`. Cards came from the `work/s82-cards` dump,
with its 35 `reversible_card` printings flattened to their front face. Four
`heuristic` seats played with `--two-headed-giant`. The first two decks were
one team:

- `boros-voltron, mono-green-stompy, mono-red-aggro, selesnya-tokens` (seeds 10101100–107)
- `gruul-counters, mono-white-weenie, jund-landfall, blc-animated-army` (10101200–207)
- `lcc-veloci-ramp-tor, dsc-jump-scare, mkc-deadly-disguise, blc-squirreled-away` (10101300–307)
- `mono-black-aristocrats, wubrg-dragons, simic-ramp, otc-most-wanted` (10101400–407)

| measurement | develop `831d5b612` | this branch |
|---|---|---|
| team combats where the active seat attacked and its teammate had a creature able to attack | 143 | 99 |
| of those, the teammate was offered an attack | **0** | **99** |
| combats with an attack where both teammates attacked | 0 / 246 | 71 / 186 |
| team combats where the active seat declined and the teammate was offered attacks | 182 | 143 |
| mean game length (rounds), 32 games | 9.53 | 8.09 |
| stalls | 0 / 32 | 0 / 32 |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` (free-for-all) | 15 / 24, 62.5% (42.7–78.8%), Elo +89 | the same 24 games, same winner on the same turn |
| strength suite (2950 positions) | judged 2350 / 2546, 0 new misses | identical |

The window that showed it: seed 10101206, round 12. Team 1 is on 14 life and
team 2 on 13. Mono-white-weenie, the active seat, sends Lyra at Lord Windgrace
and passes. Its teammate, gruul-counters, has Avenger of Zendikar 9/9, Bristly
Bill 9/9, six 5/6 trampling Plants and Duskshell Crawler 4/7, all able to attack.
That's 52 trampling power against 36 total blocker toughness. It's offered only
"Pass priority" (decision seq 1707), and the same happens in rounds 13, 14 and 15.

Tests: `TestTeammateJoinsTheAttackAfterTheActiveSeatPasses` and
`TestTeamAttackDeclarationPasses` (`game`), and
`TestTeammateIsOfferedAttacksAfterTheActiveSeatAttacks` (`legal`). The first
fails on develop with `attackers have already been declared this combat`.
