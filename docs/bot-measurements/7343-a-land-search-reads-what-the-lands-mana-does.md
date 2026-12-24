# A land search reads what the land's mana does (#7343, S75)

`Config.SearchReadsLandMana` (`search_land_mana.go`,
[bot.md](../bot.md)) has a land search read a commander's hybrid pips,
{C} in a cost, a land's second mana, and how a land sent to the hand will
enter. The server also sends, on a search's options, `produces_now` for a row
derived from other lands and `condition_unmet` for an "activate only if" row
([protocol.md](../protocol.md)).

| position | took | now takes | by |
|---|---|---|---|
| `judged-28468979-2258-s2` | Forest | Shrine of the Forsaken Gods | the switch |
| `judged-b07b72d9-545-s2` | Foreboding Ruins | Smoldering Marsh, or another of the accepted lands | the switch |
| `judged-544f4de2-1304-s0` | Forest | Plains | the switch |
| `judged-69a7f8ae-611-s0` | Dunes of the Dead | Cactus Preserve | `produces_now`, switch on or off |

Nine frozen views whose searches offer such a row carry the new fields, added
by script and checked additive (each view less the two fields equals the old
one).

Runs: develop `639a9ca08` with this change, lockstep, rotated, both seatings of
every deal, turn budget 60.

| run | table | seeds | games | result | deal pairs (on / off / split) |
|---|---|---|---:|---|---|
| head to head against `heuristic-without:SearchReadsLandMana` | m3c-eldrazi-incursion, m3c-graveyard-overdrive, otc-desert-bloom, mkc-deadly-disguise (the four windows' decks) | 7343000–7343023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 1 / 1 / 22 |
| strength suite | | | 2,635 positions | 2,165, no new miss; the four lines leave `known-misses.txt` | |

The games show no difference. They do not measure the wire fields: both sides
of the head to head read them. The change is kept for the four picks.

The first version counted every extra mana in full and missed two positions
that passed before: Shrine of the Forsaken Gods over the Urza's Mine that
completes Tron (`judged-69625d51-1751-s3`), and Simic Growth Chamber, whose
second mana costs a land (`judged-e882ca07-1408-s1`). Restricted mana now
counts half, and a land that returns another on entry gets nothing here.

Not read: a reveal land's types. The view does not say what Foreboding Ruins
wants revealed, so it only loses ties, even with a Swamp in hand.
`condition_unmet` is read before the card enters, so a land that would itself
be the seventh still says unmet.
