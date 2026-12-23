# Lost games on the standard tables (#3615 round 11, S75)

The middle game, rounds 4–10: development, card advantage, when to commit
to the board. On develop `98c3df32e`, today's heuristic played
`heuristic-pinned` in **252 games**: two chairs each, the curated tables
A–C, seeds 11000–11041, both seatings of every deal, lockstep, rotation,
turn budget 60, with decision logs (a throwaway driver over
`botarena.Play`, replaying `boteval strength`'s games). Decks came from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Current 140, pinned 111, one draw (a stall): 55.8% (49.6–61.8), Elo +40
(−3 to +83); the same policy won both seatings of 30 deals for today's
heuristic and 16 for the pin. By table: A 45/39, B 41/43, C 54/29.

Each of the 111 lost games was condensed to a turn-by-turn record (boards,
the current seats' hands, every event, and each contested decision with
the heuristic's top candidates) and reviewed for its turning point and the
current-side decision that caused it. Scripts then counted two patterns
across all 111 losses. 19 windows were judged **blind** (the seats
renamed, the bot's pick hidden): 11 judged, 7 arguable, 1 trivial.

| decisive cause | issue | lost games |
|---|---|---:|
| removal at a non-threat while the winner's engine stays | #6719 | 14 |
| a removal card cast at a weak pick while its best pick is held | **#6767** | 13 (49 windows in all) |
| attack target: the other current seat attacked while a baseline runs away | #6723 | 20 |
| a held answer never fires; tapped out over an answer | **#6770** | 9 |
| life paid for little (Sylvan Library, Feed the Swarm, Ashes to Ashes) | #6713 | 7 |
| attacks with the blockers it needs | #6608 | 5 |
| a kill on board not taken (Ziatora's trigger, Raging Ravine) | #6724 | 5 |
| removal discarded to hand size | **#6768** | 4 (15 discards in all) |
| a wipe held while the board grows | #6722 | 4 |
| damage and removal ignore what is already happening | **#6771** | 4 |
| counterspells; destroy at indestructible Purphoros; small removal | #6717, #6699, #6700 | 3, 3, 2 |
| one-offs (companion over removal, wipe into drains, mulligan, draws) | — | 9 |
| none: screw, the winner's deck | — | 7 |

## A removal card at its best pick (#6767)

The hold rules decide pick by pick, so a card held at its best pick was
cast now at a weaker one that no hold covered. `Config.KeepBestPick` casts
it at the best pick when the decision spends it now. A first version held
the card instead; it lost games, because a held answer often never fires
(#6770), so it was replaced. Re-deciding every logged window of the 111
losses changes 45 decisions, every one the same card moved to a better
pick: Path to Exile from Gray Merchant to Hydroid Krasis, Utter End from
Sol Ring to Woe Strider, from a Thopter to Voracious Hydra (15.63), Murder
from Syr Konrad to Uro.

Head to head, two seats with the change against two without
(`heuristic-nobestpick`), all four with #6768's discard floor, the curated tables, seeds 1000–1023, both
seatings, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| version | games | current / other | share | Elo | deals won both ways |
|---|---:|---|---|---|---|
| hold the card for its best pick (dropped) | 144 | 66 / 78 | 45.8% (37.9–54.0) | −29 (−86 to +28) | 2 current, 8 other |
| hold, seeds 1000–1031 | 192 | 89 / 103 | 46.4% (39.4–53.4) | −25 (−74 to +24) | 3 current, 10 other |
| **cast it at its best pick (kept)** | **144** | **71 / 73** | **49.3% (41.3–57.4)** | **−5 (−61 to +52)** | **3 current, 4 other** |

The kept version is noise in games and is kept for the decisions it fixes.
In the suite, `judged-b8821bec-1134-s2` (Utter End at Kalonian Hydra, not
Ancient Greenwarden) passes; nine positions joined the `judged` area, two
passing and seven known misses under #6719, #6724, #6771 and #6699.
