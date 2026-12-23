# A lookahead that compares like with like, and the keep-home price on table B (#6642, #6652, S75)

Both are measurements, with no change to the bot. All runs: develop
`fc6fbe719`, 2026-12-18 UTC, four seats, both seatings of every deal,
`--rotate --lockstep`, turn budget 60, Wilson 95%, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
to their front face.

## The lookahead (#6642)

The spike lost because its forecast sees one channel, board combat: a
creature or a removal pick changes it, a land, a rock, a draw spell or a
drain does not, so it was a bonus to any body over any other move.
A second version, rebased on develop, removes that bias:

- no adjustment while a land drop is on offer;
- only casts the forecast models (a creature, or removal its declared
  purpose aims at an opposing permanent) are re-ranked, only against
  today's best cast, and only when that cast is modelled itself, so a
  move it cannot see is never pushed down;
- a candidate's adjustment is its forecast less the best cast's, so the
  best cast keeps today's price;
- across every kind of cast, `CrackBackDeath` for each lethal
  crack-back a cast stops (the one channel nothing else prices).

Asked every logged decision of 12 all-heuristic games (4 per curated
table, seeds 11000–11003, 11100–11103 and 11200–11203), it changes **5 of 4,595
precombat main-phase decisions** and none elsewhere (the spike: 29 of
5,275, 12 of them a cast before the land drop). Without the survival
term it changes 3. The strength suite is identical with it on and off
(729 of 896, no new misses).

| run | seeds | games | result | deal pairs won both ways (lookahead / off) |
|---|---|---:|---|---|
| head to head, `heuristic-lookahead` against `heuristic`, curated A–C | 1000–1063 | 384 | 192 / 192, 50.0% (45.0–55.0), Elo +0 (−35 to +35) | 6 / 6, 180 split |

It no longer loses (the spike: −7 and −33), but it cannot win: once it
compares like with like it rarely disagrees with today's price, and a
change in one decision of a thousand is far below what 384 games
resolve. Within the heuristic's own board model there is no lookahead
left to buy. It is not shipped; the code is on branch
`feat/bot-r11-lookahead-ref-lookahead` for reference. What remains is
the spike's second recommendation: a local forward term priced inside
today's score for each known miss class.

## The keep-home price on table B (#6652)

Table B is mono-green-stompy, mono-white-weenie, boros-voltron and
wubrg-dragons. Seeds 1000–1191, 384 games a run.

| run | result | deal pairs won both ways (this / other) | weenie, then stompy: wins with this side holding it / with the other side holding it |
|---|---|---|---|
| `heuristic` against `heuristic-noblockersathome` | 189 / 195, 49.2% (44.3–54.2), Elo −5 (−40 to +29) | 16 / 19, 157 split | 67 / 66, 32 / 37 |
| `heuristic` against `heuristic-pinned` | 206 / 177, 1 draw, 53.8% (48.8–58.7), Elo +26 (−8 to +61) | 47 / 33, 111 split | 75 / 69, 28 / 30 |
| an aggressor's share, against today's price | 194 / 190, 50.5% (45.5–55.5), Elo +4 (−31 to +38) | 2 / 0, 190 split | 71 / 70, 35 / 35 |

The 192-game lean #6652 reported (weenie 34 / 41) is gone at 384 games
on today's develop: weenie wins 67 with today's price and 66 with it
off, and today's heuristic leads the pin on table B (+26). The share variant (`Config.KeepHomeRaceShare` 0.5: an attacker of
a bot with more creatures and more power than any one opponent pays
half the crack-back's life cost, a lethal crack-back in full) changed
the result of 2 deals of 192. It applies only when the bot outnumbers
every opponent, and then its blockers at home usually stop each
attacker of the crack-back already, so the keep-home price is near zero
and the share has little to discount. Stompy is a few games behind in
both runs (32 / 37 against the switch off, 28 / 30 against the pin),
inside the noise. The price is kept as it is; the variant is on branch
`feat/bot-r11-lookahead-ref-keephome` for reference.
