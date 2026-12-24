# Ramp the bot can cast (#7632)

Four switches ([bot.md](../bot.md)) and one catalog declaration.

| change | positions it takes |
|---|---|
| `IdleRockKeepsPayable`: an idle rock keeps mana only for an instant this turn's mana could pay for | `judged-bac9e9cc-1405-s0`, `judged-736069b1-540-s2` |
| `IdleRockSurvivesEntry`: a mana creature that dies as it enters is no idle rock | keeps `judged-052c330a-1621-s3`, which the first switch alone loses |
| `AnimateNeedsUntapped`: a manland is not animated with its own mana | `judged-8055d270-2764-s3`, `judged-f1de7fdc-1591-s2` |
| `PriceSearchedLandDrop`: with no land to play, Cultivate's second land is the turn's land drop | `judged-893461d7-647-s2` (Cultivate +2.60 to +3.40, over a 3/3 at +3.25) |
| Ob Nixilis, the Fallen declares his landfall's three counters | none; see below |

`issue7632_test.go` holds each position with its switch on and off.
The strength suite is 2177 of 2637 (develop `cdb6d8717` 2172, pin 787), with no
new miss.

| measurement (curated tables, seeds 1000–1003, both seatings) | games | result |
|---|---:|---|
| head to head against `heuristic-without:` all four | 24 | 12 / 24, 50.0% (31.4%–68.6%), all 12 pairs split |

Every pair split, so the games show neither a gain nor a harm. 24 games would
only show a very large change, the four switches were measured together, and
the run does not count how often each one changed a move. The games ran before `IdleRockSurvivesEntry` read the
declared sweep in place of the row's label; both find
Elesh Norn, Grand Cenobite, the only such card in the curated decks. The supplied card
dump lacked 337 cards the decks name, so the run used a copy completed from
Scryfall's collection endpoint.

## Still missed

- `judged-e4d27b79-1549-s3` (Farseek over Druid Class): the frozen Ob Nixilis
  declares no landfall payoff. With the declaration a live view now carries,
  Farseek is cast (`TestFarseekCountsObNixilisOnALiveView`). Rampaging Baloths'
  4/4 is still priced as any token, since `landfall_payoff` carries no token size.

## The tutor that finds only lands

Those switches also left `judged-9dc63ca9-1312-s0`: the turn plan cast Harrow,
Rampant Frogantua and Eternal Witness (+6.25), since Sylvan Scrying declared
`tutors` 1, as Demonic Tutor does. A purpose now says how many of its `tutors`
can only be a land put into the hand (`tutors_land_to_hand`), on 167 cards.

| at the position | Sylvan Scrying | the plan |
|---|---:|---|
| before | +0.60 | Harrow, Frogantua, Witness (+6.25) |
| the field, `PriceSearchedLandDrop` alone | +0.60 | the same (+6.25) |
| the field and `PlanSearchedLandMana` | +0.60 | Sylvan Scrying, Frogantua, Witness (+6.75) |

The price does not move: the bot already makes the mana its hand wants and has
no landfall payoff, so one more source is worth nothing. What was missing is
the land's mana this turn. The bot has seven, the three casts cost eight, and
the land found, played as the turn's drop, pays the eighth. The plan already
counted a land that Harrow puts down untapped in the same way. No weight
changed.

**The Sylvan Scrying re-capture.** The frozen view predates the field, so its
Sylvan Scrying now carries `tutors_land_to_hand: 1`, as a live view sends
(additive, as the `help-opp` re-capture was). Its known-miss line is gone, and
`TestSylvanScryingNeedsTheDeclaredLand` holds that it misses without the field.

The strength suite, develop `bb5e82b693`:

| run | positions passed | new misses |
|---|---:|---:|
| develop | 2392 of 2751 | |
| this change | 2393 of 2751 | 0 |
| this change, on a scratch copy with the field set wherever a live view sends it (334 positions, mostly Cultivate and Kodama's Reach) | 2393 of 2751 | 0 |

Head to head against `heuristic-without:PlanSearchedLandMana`, 2026-12-24 UTC,
lockstep, both seatings, seeds 1000–1007, card data from Scryfall's collection
endpoint:

| table | games | result |
|---|---:|---|
| m3c-eldrazi-incursion, m3c-graveyard-overdrive, m3c-tricky-terrain, dsc-jump-scare | 16 | 8 / 16 |
| dsc-death-toll, otc-desert-bloom, otc-grand-larceny, m3c-tricky-terrain | 16 | 8 / 16 |
| all | 32 | 16 / 32, 50.0% (33.6%–66.4%), all 16 pairs split |

The decks hold Cultivate, Kodama's Reach or Sylvan Scrying (three of them), but
the window is rare: in the logs of 6 more games on the first table (13,078
decisions, one log cut at its size cap) the bot had such a cast on offer, a
drop left and no land in hand 3 times. `PlanSearchedLandMana` changed none of
the three moves, and the two switches together changed one. So the games show
no harm and say nothing about strength. The evidence is the position and the
tests.

What it leaves out:

- The plan takes the land to enter untapped and make any colour, as it does for
  Harrow's. The search prompt weighs a tapped land's cost, but may still take
  one for its colours, and the last cast then waits a turn.
- A cast that declares `lands` and `tutors` without the field is still read as
  a split land search, so Settle the Wilds, Bounty of Skemfar and Verdant
  Crescendo stay priced too high.
- Expedition Map, Vorinclex and other cards that search a land into the hand
  and declare no `tutors` at all are as before.
