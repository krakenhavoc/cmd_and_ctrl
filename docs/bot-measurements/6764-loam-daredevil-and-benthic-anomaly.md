# Loam's lands, the Daredevil's land drop, Benthic Anomaly's first pick (#6764, S75)

Three switches, each on in `DefaultConfig()` and off in `BaselineConfig()`:

- `DredgeCountsReturnedLands` (`dredge.go`): a dredged Life from the Loam is
  worth the land cards it takes back (`returns_lands_to_hand`).
- `CastPickCountsLandDrop` (`returned_card.go`): Dire Fleet Daredevil's pick
  may be paid for with the land the bot still has to play.
- `PriceCopyPicks` (`foreign_picks.go`): each player's leg of Benthic
  Anomaly's pick names that player's best creature
  (`choose_destination: "copy"`).

Head to head against `heuristic-without:<switch>`, both seatings, lockstep:

| switch | tables | seeds | games | result |
|---|---|---|---:|---|
| `DredgeCountsReturnedLands` | golgari-reanimator, jund-landfall, mono-red-aggro, simic-ramp; jund-landfall, golgari-reanimator, selesnya-tokens, esper-control | 6764100–6764105 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| `CastPickCountsLandDrop` | otc-most-wanted, otc-desert-bloom, otc-quick-draw, lcc-ahoy-mateys; otc-most-wanted, lcc-ahoy-mateys, otc-grand-larceny, otc-quick-draw | 6764200–6764205 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| `PriceCopyPicks` | m3c-creative-energy, m3c-eldrazi-incursion, m3c-tricky-terrain, m3c-graveyard-overdrive; m3c-tricky-terrain, m3c-creative-energy, dsc-jump-scare, m3c-eldrazi-incursion | 6764300–6764305 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |

Every pair split, so the games show no effect either way. How often each new
price changed a decision was not counted. The binary also held the dropped
rule below, on both sides of each table.

In the strength suite `judged-7a537e1e-1454-s2` and `judged-d7c8e7e3-2001-s0`
pass and leave the known misses (462 to 460); there is no new miss. Their
frozen views predate the fields, so they were given the keys a live view
sends for the cards involved. Only keys were added.

## Tried and dropped: a put-back is a redraw

`judged-f3649a03-549-s1` puts back Swiftfoot Boots and Rapid Hybridization for
Brainstorm beside Yuriko. Pricing a card put on top as the next draw, not a
discard, sent back Orochi Soul-Reaver and Rapid Hybridization: still a miss,
since the review wants a five-drop beside the Orochi. It lost its games:
9 / 24, 37.5% (21.2–57.3), Elo -89, pairs 0 / 3 / 9 split (dimir-ninjas,
azorius-counters, atraxa-superfriends, group-hug; otc-quick-draw,
m3c-creative-energy, dsc-jump-scare, otc-grand-larceny; seeds
6764000–6764005). That is within noise, but nothing spoke for it.

