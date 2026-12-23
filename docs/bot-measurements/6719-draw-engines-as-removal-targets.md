# Draw engines as removal targets (#6719, S75)

`judged-e7bdc0fd-1834-s0` (judged17): Loran of the Third Path's destroy
took a 1/1 Thopter token (+2.12) over an opponent's Rhystic Study (+1.68),
because no draw engine said how often it draws. Rhystic Study now declares
`{fires: opponent_cast, draws: 1}` (ADR 0241's amendment of 2026-12-21),
Guardian Project `{fires: creature_enters, draws: 1}` and Elemental Bond
`{fires: creature_enters, draws: 1, draws_at_power: 3}`, and
`Config.PriceDrawEngines` (`draw_engines.go`) prices the `opponent_cast`
row and an opponent's `draws_at_power` draw. The Study is now 2.64 and is
taken; the position leaves `known-misses.txt`. The frozen views of the
strength suite that hold the three cards carry the declared fields,
additively, as a live view does. `judged-b602e94c-920-s3` still misses:
Guardian Project (3.04) and Elemental Bond (2.16) rise, but a Saga at lore
1, The Mending of Dominaria, is still priced as a whole permanent (3.44).
`TestRemovalTakesAnOpponentsRhysticStudy`,
`TestRhysticStudyIsPricedByOpponentsCasts` and
`TestAnOpponentsElementalBondCountsItsDraws` pin the rule. Off in
`heuristic-nodrawengines`.

Branch `feat/bot-r11-targets6-1` on roll-up 18 (`rollup/s75-18`, which
carries the judged17 positions) plus `feat/bot-r11-targets5-2`
(`opposing_yield.go`), 2026-12-21 UTC, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation, turn
budget 60, Wilson 95% intervals, no stalls. The mixed tables are #3615
round 12's M1–M8 as explicit `--tables` lineups; every draw engine above is
in one of their decks (esper-control, izzet-spellslinger and
azorius-counters hold Rhystic Study, otc-desert-bloom, dsc-death-toll,
m3c-graveyard-overdrive and selesnya-tokens Guardian Project, gruul-counters
Elemental Bond).

| measurement | seeds | games | result | deal pairs: current / other / split |
|---|---|---:|---|---|
| head to head against `heuristic-nodrawengines`, mixed M1–M8 | 111000–111005 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 1 / 1 / 46 |
| `boteval strength` against the pin, mixed M1–M8 | 111100–111103 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 12 / 8 / 12 |
| the same deals, `heuristic-nodrawengines` against the pin | 111100–111103 | 64 | 35 / 29, 54.7% (42.6–66.3), Elo +33; 63 of 64 games the same winner, 59 the same turn | 11 / 8 / 13 |
| strength suite | | 1132 positions | 992, the pin 475 (991 before; only `judged-e7bdc0fd-1834-s0` changes), no new miss | |

The one game that changed winner (M4 111100, first seating) went to the
change. The switch-off arm still reads the three new declarations through
`PriceEngineYield` and `PriceOpposingYield`, so it is develop's pricing of
Rhystic Study and of a draws_at_power row, not the base commit's.
