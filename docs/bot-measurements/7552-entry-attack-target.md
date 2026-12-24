# #7552: what a creature put in attacking attacks

**What changed.** "What does it attack?", asked for a creature put onto the
battlefield attacking (Arthur, Marigold Knight; Winota, Joiner of Forces), was
answered with the first opponent listed. The prompt now names each answer's
defender and the attacker, and the bot prices the answer as that attack:
blockers, kills, planeswalkers, and how close the seat is to dying.

**Switch.** `Config.PriceEntryAttacks`; off with
`heuristic-without:PriceEntryAttacks`.

**Games.** Four seats, two chairs a side, lockstep, each deal played twice with
the chairs swapped, six deals a table, seeds 7552000 to 7552005, no stalls.
Tables: blc-family-matters (it holds Arthur), mkc-blame-game,
m3c-graveyard-overdrive, otc-grand-larceny; and blc-family-matters,
dsc-death-toll, otc-desert-bloom, mkc-deep-clue-sea.

| current side | against | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| with the change | the switch off | 24 | 12 | 50.0% (31.4% to 68.6%) |
| with the change | `heuristic-pinned` | 24 | 15 | 62.5% (42.7% to 78.8%) |
| develop `2b256bb622` | `heuristic-pinned` | 24 | 15 | 62.5% (42.7% to 78.8%) |

**Suite.** 2092 of 2549 before (develop `2b256bb622`) and after, no new misses.
"After" is the branch with #7548 and #7553 too, as are the games.

**Why it is kept.** The unit tests show the pick going to the seat where the
attack is worth most, where the old rule took the first in the list. Nothing
measured got worse.

**What the games cannot show.** Any gain. The two seatings of a deal ended on
different turns in 2 of the 12 deals and had the same winning seat in all 12,
so the pick seldom came up or seldom mattered. blc-family-matters won none of
its 24 games against the switch. 24 games would not see a change of a few points.
