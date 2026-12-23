# Exile at an indestructible permanent, and Eldrazi Confluence's picks (#7088, #7086, S75)

`Config.ExileIgnoresIndestructible` keeps `PriceWastedTargets`' whole
removal price on a pick of an indestructible opposing permanent by a cast
that declares `RemovesByExile` (Anguished Unmaking at Purphoros, 52012 A
T8). `Config.StackShrinkPicks` (`stacked_shrinks.go`) adds up Eldrazi
Confluence's +3/-3s on one creature, and `Config.PriceFlickers`
(`flicker_picks.go`) prices its flicker as removal only on a token (54505
A T5). `exile_indestructible_test.go` and `confluence_picks_test.go` cover
them, each failing with its switch off. `heuristic-noremovalpicks` turns
all three off.

On roll-up 18 the exile price made Despark at Purphoros outrank
Elspeth's free +1 in #7060's `free-before-hold-09be7838-1024-s1`, so
`Config.LoyaltyBeforeCast` (`loyalty_before_cast.go`) makes a free plus
loyalty ability before an instant or a sorcery that declares no sweep
(`loyalty_before_cast_test.go`; `heuristic-loyaltyaftercast` turns it
off). Measured first on every cast, it was 30 / 64 head to head with one
deal to three won twice, so it was narrowed to instants and sorceries:
a +1 may want a permanent out first (a counter on the new creature, a
token doubler).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
2026-12-21 UTC. The first two head to heads ran on develop `7e6c6e377`
plus the three prices, the rest on `ae5257a38` (roll-up 18) plus the
whole branch. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-freegrantedsacrifice`, the blc precon table and the three Gourmand decks' mixed tables | 61000–61007 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength` against the pin, precon tables | 62000–62003 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 10 current, 0 pinned, 14 split |
| the same, with the switch off (develop) | 62000–62003 | 48 | 34 / 14, the same | the same |
| `boteval strength` against the pin, mixed M1–M8 | 62100–62103 | 64 | 41 / 23, 64.1% (51.8–74.7), Elo +100 | 15 current, 6 pinned, 11 split |
| the same, with the switch off (develop) | 62100–62103 | 64 | 41 / 23, the same | the same |
| strength suite | | 1038 positions | 915, as develop (no new miss); the pin 457 | |

The games cannot tell: the window is rare (Gourmand's Talent on the
battlefield, a nontoken artifact and two spare mana with nothing better).
The change is kept for the clearly wrong trade it removes
(`TestGrantedFoodRowPaysForSolRing`, `TestGrantedFoodRowOnATokenKeepsItsProxy`).
