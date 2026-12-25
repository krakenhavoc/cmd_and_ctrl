# Kardur, Doomscourge's cast is a mass goad (#8291)

Catalog only, so there is no `Config` switch: Kardur, Doomscourge declares
`Purpose.GoadsOpponents`, which #7154's `Config.PriceMassGoad` (`mass_goad.go`'s
`massGoadValue`) reads on any cast. Its enter trigger is CR 701.15b's two goad
requirements on every opposing creature until the caster's next turn, so the cast
is priced by the attacks it turns away on top of the 4/3 body. bot137, develop
`7618cc77e`, 2026-12-25 UTC, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| measurement | develop `7618cc77e` | the branch |
|---|---|---|
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89; pairs 4 / 1, 7 split | identical, game for game |
| strength suite | 2666 / 2871, pinned 878, 0 new misses | 2666 / 2871, pinned 878, 0 new misses |

0 stalls. No arena deck plays Kardur, so the games can't show the change, and
`kardur_goad_test.go`'s positions are the evidence: against three opponents' four
creatures Kardur is cast over a vanilla 5/4 for the same four mana (with
`PriceMassGoad` off the 5/4 wins); into an empty board the 5/4 wins; with one
opponent left whose 9 power would reach the bot's 8 life, Kardur is declined.
`TestMassGoadsDeclareIt` holds the card to its declaration.
