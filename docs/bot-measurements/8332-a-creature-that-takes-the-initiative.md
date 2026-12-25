# A creature that takes the initiative is priced with it (#8332)

`Config.PriceInitiativeCasts` against `heuristic-without:PriceInitiativeCasts`,
bot137, develop `7618cc77e` plus the branch, 2026-12-25 UTC.
`effects.WhenThisEntersYouTakeTheInitiative`, the enters row of 18 catalog cards,
declares `Purpose.TakesInitiative` (`takes_initiative` on the wire), and
`crown_cast.go`'s `crownCastValue` prices the cast at `CrownCards` cards while the
bot doesn't hold the initiative, as #8104 prices the monarch's. `boteval strength
--no-suite --current heuristic --baseline heuristic-without:PriceInitiativeCasts
--seeds 4 --seed 13730000 --tables curated`: two chairs of each, every deal in both
seatings, lockstep, rotation, with the `work/s82-cards` dump and its 35
`reversible_card` printings flattened.

| tables | games | switch on wins | Wilson 95% | deals won by the same side in both seatings (on / off) | split |
|---|---:|---:|---|---|---:|
| curated | 24 | 12, 50.0% | 31.4–68.6 | 0 / 0 | 12 |

0 stalls, 0 draws. Every deal split: no arena deck plays an initiative card.
`initiative_cast_test.go`'s positions are the evidence. With nobody holding the
initiative, or an opponent holding it, Undermountain Adventurer (a 3/4 for five)
is cast over a vanilla 5/5 for five; with the switch off the 5/5 wins. Once the
bot holds the initiative, the 5/5 wins. `TestInitiativeEntersDeclareIt` holds the
18 cards to the declaration.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`: 15 / 24, 62.5%
(42.7–78.8), Elo +89, as develop. The suite is 2666 / 2871, as develop, with 0 new
misses when run alone (`--no-games`). Run beside two games, one position,
`judged-43378bff-798-s2`, missed; it passes alone on the branch and on develop.
