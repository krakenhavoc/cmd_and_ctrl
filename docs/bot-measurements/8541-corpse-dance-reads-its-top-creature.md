# Corpse Dance is priced by its top creature card (#8541, S75)

`Config.PriceTopCreatureReturns` (`top_creature_return.go`, read in
`moves.go` beside #7709's empty-return decline; off =
`heuristic-without:PriceTopCreatureReturns`). On in `DefaultConfig`, off in
`BaselineConfig`. The switch is in `config_graveyard.go`. Wire:
`returns_top_creature_for_turn` on Corpse Dance and Shallow Grave.

| run | games | on wins | share (95% CI) | deals alike in both seatings | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two `heuristic-without:PriceTopCreatureReturns`, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40: a local Karador reanimator list (not committed, like #8528's; it holds both cards), `mkc-revenant-recon`, `golgari-reanimator`, `m3c-graveyard-overdrive`, seeds 19600200–219 | 40 | 20 | 50.0% (35.2–64.8%) | 19 / 20 | — |
| `boteval strength --tables curated --seeds 8` vs the pin `7f9090ce8b6f`, develop `de9ffbc72` | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931 |
| the same, branch | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931, 0 new misses |

0 stalls and 0 draws. The deck that won a deal won it in both seatings, so
the head to head is noise. The one deal that differed (19600200) had the
same winner a turn later. With the switch on the Karador seats cast Corpse
Dance once in 124 offers, against twice in 6 offers with it off: the empty
casts that kept the card from being offered again are gone. Shallow Grave
was cast once either way. The curated tables hold neither card, and the
branch played develop's 48 games against the pin. Kept because it removes
a clearly wrong decision and changes nothing else measured.

Tests: `aiseat/heuristic` `top_creature_return_test.go` (an empty
graveyard or one of instants declines the cast, and the switch off casts
it; Ghalta on top adds the hasty attack; a 1/1 put there after Ghalta is
what is priced), and `cards/coverage`
`top_creature_return_purpose_test.go` (the declaration matches the printed
text in both directions).
