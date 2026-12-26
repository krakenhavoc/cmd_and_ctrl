# A returned saver: measurements (#6699, S75)

`Config.ReturnPricesSaver` ([the entry](../bot/6699-a-returned-saver-is-worth-the-creature-it-protects.md)),
on `feat/bot-r11-bot191-1`. The games ran on develop `2c55579e7` (roll-up 116).
The branch was then rebased onto `4cada6539` (roll-up 117) and the suite run
again there.
Decks were dealt from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened and its 2,411 art-series rows dropped.

**The suite** (`boteval strength --no-games`): 2,731 → 2,732 of 2,928 agree
on roll-up 116, and 2,735 → 2,736 on roll-up 117. In both, the only change is `judged-aa250e96-1445-s1`, from disagree to agree. Its
picks are Mother of Runes 5.81 (1.85 for the body, 3.96 for the save), Esper
Sentinel 5.65, Knight of the White Orchid 4.50, Myriad Landscape 1.50 and
Mikaeus 0.00. The margin is thin: Sentinel's price is unchanged.

**The games.** Of the curated decks, only `mono-white-weenie` holds a saver
(Mother of Runes) and a graveyard return (Sun Titan), so both runs used its
table, `mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons`.
That was 32 deals from seed 1000, each played in both seatings, with turn
budget 60.

| run | games | today's side won | Wilson 95% | deals won in both seatings |
|---|---|---|---|---|
| head to head: `heuristic` vs `heuristic-without:ReturnPricesSaver` | 64 | 32 | 38–62% | 0 for either side, 32 split |
| develop `2c55579e7` vs the pin `7f9090ce8b6f` | 64 | 45 | 58–80% | 16 develop, 3 pin, 13 split |
| this branch vs the pin | 64 | 45 | 58–80% | 16 branch, 3 pin, 13 split |

Against the pin, all 64 games had the same winner in the same number of turns
as develop's. In the head to head every deal split, so the switch changed no
result. It is noise in the games. The fix is kept because it takes out a
clearly wrong pick with no regression in the games or the suite.
