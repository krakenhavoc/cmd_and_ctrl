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
- `judged-9dc63ca9-1312-s0` (Sylvan Scrying): the turn plan casts Harrow,
  Rampant Frogantua and Eternal Witness (+6.25). Sylvan Scrying declares
  `tutors` 1, as Demonic Tutor does, so nothing on the wire says it supplies a
  land drop. That needs a new purpose field.
