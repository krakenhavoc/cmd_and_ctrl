# An upkeep draw that costs life (#8169, data89)

data89 (#3615) played 24 all-heuristic four-seat precon games on develop
`11d2682b6` (roll-up 86), seeds 8989000 + 100·t + g. **Phyrexian Arena was
priced at a flat +0.90 in all 21 of its own-main-phase offers.** Its "At the
beginning of your upkeep, you draw a card and you lose 1 life" declared
nothing, so the cast was a bare enchantment. In seed 8989302 seat 1 held it
from round 3 to round 12 at 40 to 62 life and cast Kodama's Reach (+2.60),
Cemetery Tampering (+1.50), Obsessive Skinner (+1.18) and Zulaport Cutthroat
(+2.08) over it.

**The change.** The Arena's trigger declares `Purpose{Fires: your_upkeep,
Draws: 1, ControllerLosesLife: 1}`. The purpose guard now accepts
`ControllerLosesLife` on a your_upkeep trigger, as it does on a your_first_main
one. `Config.PriceUpkeepRowLife` (`upkeep_row_life.go`; off is
`heuristic-without:PriceUpkeepRowLife`) prices such a row as engine_yield.go's
two firings, less their life on `LifeCostValue`'s curve, as
`first_main_rows.go` does for Black Market Connections. A yield below nothing
counts as none. The same charge applies when the heuristic prices an
opponent's Arena as a removal target (`opposing_yield.go`). Off, a your_upkeep
row that declares a life cost isn't read, as before.

| measurement | result |
|---|---|
| unit tests (`issue8169_test.go`) | a card each upkeep adds two cards' price; at 1 life a firing it sits between the bare card and the free row; at 39 a firing it is the bare card; off, the declared Arena is priced as the undeclared one; the Arena beats a bare 2-mana enchantment |
| data89's T3 deals replayed on the branch (seeds 8989300–307, `mkc-deep-clue-sea, otc-most-wanted, m3c-eldrazi-incursion, dsc-death-toll`) | 8989302 seat 1 casts the Arena in round 3 (+3.06), where develop never cast it; 8989307 seat 2 in round 6 (+3.06); 8989300 seat 3 in round 5 at 10 life (+2.26). Winners are unchanged in all 8 deals |
| head to head on vs off, `dsc-death-toll, dsc-death-toll, otc-most-wanted, m3c-eldrazi-incursion`, seeds 8169000–015, both seatings | on 17 / 32, 53.1% (Wilson 36.4–69.1); deals won by the same policy in both seatings on 1 / off 0, split 15. The Arena was cast in 6 of 8 seat-games each side, after 36 offers with the switch and 48 without |
| head to head on vs off, `mardu-vampires, mardu-vampires, golgari-reanimator, simic-ramp` (curated), seeds 8169100–115, both seatings | on 14 / 32, 43.8% (Wilson 28.2–60.7); same policy both seatings on 1 / off 3, split 12. Cast after 17 offers with the switch, 51 without |
| both tables | on 31 / 64, 48.4% (Wilson 36.6–60.4), 0 draws, 0 stalls. Noise: one card in a hundred-card deck |
| `boteval strength --seeds 4` (curated tables, flattened `work/s82-cards` dump) against the pin, develop `11d2682b6` vs branch | identical game for game: 14 / 24 (58.3%, 38.8–75.5%), Elo +58, pairs 6 (4 / 2) / 6 split, 0 stalls. Suite 2618 / 2835 (pin 857) on both, 0 new misses |

All four head-to-head runs used lockstep, rotation, `--block-grace 0`, turn
budget 40, 40 life, `GOMAXPROCS=1` and the flattened dump.

Kept because it removes a clearly wrong decision (a card-advantage engine
cast only as filler, or never), with no regression in games or the suite.
Other "your upkeep, draw" rows (Bringer of the Blue Dawn's may-draw-two,
Convalescent Care's conditional draw) still declare nothing.
