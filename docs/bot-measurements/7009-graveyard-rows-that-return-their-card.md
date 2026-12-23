# Graveyard rows that return their card (#7009, S75)

`Config.PriceGraveyardReturns` (`graveyard_return.go`). Found by #3615's
precon sweep (develop `ed1fd14ef`, 228 games): encore (Amphin Mutineer,
Lamentation), unearth (Salvation Colossus) and Skeleton Crew's "{5}{B}:
Return this card from your graveyard to the battlefield tapped." declared no
purpose and kept the flat `ActivateBase` (0.50); none was used in 84 offers.
The row now declares `returns_source` (`battlefield`, `unearth` or
`encore`; `effects.Encore` and `effects.Unearth` set it for every encore
and unearth card) and is priced by the creature it returns. A graveyard
card's rows ride `zone_abilities`, not `activated_abilities`: the first
build read the wrong list and priced nothing in games, which the arena's
Cards section showed (Skeleton Crew still 0 of 8); the tests now build the
row where the wire puts it. `heuristic-flatgraveyard` turns it off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, develop `2414d1280` plus this change. The mixed tables are a
graveyard-row precon beside an aggro, a combo/aristocrats and a control
curated deck: lcc-ahoy-mateys, mono-red-aggro, orzhov-aristocrats,
esper-control; lcc-blood-rites, mono-white-weenie, mono-black-aristocrats,
izzet-spellslinger; mkc-revenant-recon, boros-voltron, orzhov-aristocrats,
esper-control; m3c-creative-energy, mono-green-stompy,
mono-black-aristocrats, izzet-spellslinger.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatgraveyard`, precon tables | 61000–61005 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 (−80 to +80) | 0 / 0, 36 split |
| head to head against `heuristic-flatgraveyard`, the four mixed tables | 62000–62003 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60005 | 71 | 43 / 28, 60.6% (48.9–71.1), Elo +75 (−7 to +156) | 12 / 5, 18 split |
| the same deals, develop against the pin | 60000–60005 | 71 | 43 / 28, 60.6%, Elo +75 | 11 / 4, 20 split |
| `boteval strength` against the pin, the four mixed tables, this change and develop | 62000–62003 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22, both; every game the same winner | 3 / 2, 11 split |
| strength suite | | 1032 positions | 891, as develop (the same misses); the pin 454 | |

The 72nd precon deal (m3c table, seed 60000, unswapped) hangs the engine on
develop as here (#7021); both runs are compared over the 71 that finished.
Two changed winner, one each way.

Use, `boteval arena` with four heuristic seats on the lcc precon table, 10
games from seed 50000, rotated, lockstep: Skeleton Crew's return was taken
in 2 of 3 windows with the change and 0 of 8 on develop, and lcc-blood-rites
won 2 games against 1. Encore and unearth came up too rarely on these deals
to show a use. The games cannot tell the change from noise; it is kept for
the clearly wrong price it removes (`TestSkeletonCrewReturnsForItsBody`,
`TestEncoreAttacksEachOpponent`, `TestUnearthAttacksThisTurn`).
