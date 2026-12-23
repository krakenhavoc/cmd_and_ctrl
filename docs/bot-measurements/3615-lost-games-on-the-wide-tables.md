# Lost games on the wide tables (#3615 round 11, S75)

Round 11 learned from games lost to the pin on the wide tables D and E
(#6672), where the curated decks' tuning does not reach. **The games:**
256 four-seat games on develop `98c3df32e`, today's heuristic (two chairs)
against `heuristic-pinned` (two chairs), seeds 9000–9063 on each table,
both seatings of every deal, lockstep, rotation, `--block-grace 0`, decision
logs in `all` mode with no size cap (the 256 MiB default cut the end off
long games). Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. **Current 141, pinned 114, 1 draw:**
55.3% (49.2–61.3); table D 73 / 55, 57.0% (48.4–65.3); table E 68 / 59,
53.5% (44.9–62.0).

**The review.** Each of the 114 lost games was condensed to a turn-by-turn
record (snapshots, the game log, every non-trivial decision of the
heuristic seats with its alternatives) and read for the turn it turned and
the heuristic decision that caused it. 97 flagged windows were then judged
**blind**, as in [Judged positions](3615-judged-positions.md): seats
renamed, every legal move and the oracle text shown, the bot's pick and
scores hidden. 29 were confirmed as the bot's mistake, 18 bot right, 50
arguable.

| cause | issue | lost games where decisive | blind: confirmed / bot right / arguable |
|---|---|---:|---|
| removal at a non-threat while the winner's engine stays | #6719 | 14 | 5 / 0 / 9 |
| **dead to the next attack** (no chumps at 53 life against 71 power, five blockers tapped for a 2/3, alpha strikes into the crack-back) | **#6791** (new) | 13 | 3 / 6 / 4 |
| life paid for little (Feed the Swarm at 2–10 life, Ripples of Undeath at 4, Phyrexian Arena under Descent) | #6713 | 11 | 5 / 1 / 5 |
| **the bot decks itself** (draws, dredges and landfall exiles under the table's draw engines) | **#6790** (new) | 7 | 1 / 1 / 5 |
| **planeswalker abilities** (Elspeth's −3 with nothing of power 4, Teferi's −3 killing Teferi, Windgrace's +2 discarding a castable Hydra) | **#6788** (new) | 6 | 3 / 0 / 3 |
| mulligans | #6702 | 5 | 2 / 1 / 2 |
| Toxic Deluge's X | #6711 | 5 | 1 / 1 / 3 |
| Lord Windgrace's −11 | #6716 | 4 | 0 / 3 / 1 (the six-target move is never offered) |
| attack target | #6723 | 4 | 1 / 2 / 1 |
| instant-speed timing | #6696 | 4 | 1 / 0 / 2 |
| **Descent into Avernus**, a symmetric upkeep damage engine | **#6793** (new) | 3 | 1 / 0 / 2 |
| **protection that protects nothing** (Mondrak's indestructible counters against an exile, Dawn's Truce without its gift) | **#6789** (new) | 2 | 2 / 0 / 0 |
| held wipe, symmetric draws, beneficial picks, missed kill, counterspells, wipe into indestructible, wipe into drains | #6722, #6714, #6715, #6724, #6717, #6699, #6712 | 11 | 4 / 1 / 6 |
| other single causes (tutor pick, discard picks, bounce target, wipe into a sacrifice outlet) | — | 9 | 0 / 2 / 7 |
| none (variance, the pin drew better) | — | 19 | — |

A game can show two causes (118 rows for 114 games). **Suite.** 30 positions join the `judged` area: 25 of the 26
blind-confirmed windows the heuristic gets wrong (known misses; the pin
misses all of them too), and 5 clear windows it gets right (both pass).
The 26th, Elspeth's −3 (#6788), comes with its fix, and so does a
hand-labelled position for Mondrak's second counter (#6789). Three
confirmed windows were left out, because the judge's only point was "play
the land first".
