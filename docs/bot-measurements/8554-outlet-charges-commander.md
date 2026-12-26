# #8554: a sacrifice outlet charges the bot's commander its recast (judged97)

**Change.** `Config.OutletChargesCommander` (`outlet_commander.go`; the field
is in `config_permanents.go` after `AltCostSacrificeLoss`; off =
`heuristic-without:OutletChargesCommander`). The bot's own commander,
sacrificed to pay an activated ability's cost or a spell's additional cost, is
charged `CommanderBonus` and the tax of its recast (`CommanderTax` for that
cast and for each one already made, CR 903.8), as `sacrificeLoss` charges an
edict. The charge is scaled by the chance the bot keeps the commander
(`dyingAnyway`, `exiledAnyway`). It is added where an activation's and a
cast's sacrifice cost is priced (`moves.go`), and not in `sacrificeCost`. The
reason is that `sacrificePayoffCost` adds `sacrificeLoss` on top of
`sacrificeCost`, so a "you may sacrifice" prompt already charges the
commander once.

**The windows.** Both are orzhov-aristocrats (Teysa Karlov), beside Yawgmoth,
Thran Physician, with nothing on the stack.

| position | window | develop | branch |
|---|---|---|---|
| `judged-e4121da6-1613-s0` | 9700300 r9, Teysa just recast | sacrifice Teysa for a card and a −1/−1 counter on Purphoros (+1.39) | pass |
| `judged-f4c94d59-1029-s0` | 9700304 r6, Doomed Traveler in hand | sacrifice Teysa, the counter on Covetous Dragon (+6.81) | the same move at +3.31: a known miss, because #8557 prices the counter as removal of the 6/5 |

The sacrifices this round's games made in response to removal or a wipe
(Mortify on Syr Konrad, Day of Judgment, Austere Command) cost the commander
nothing extra, because it was dying anyway.

| measurement | result |
|---|---|
| tests | `TestOutletKeepsTheCommander8554` (switch on: pass; off: the sacrifice), `TestOutletChargesTheCommander8554` (the 9700304 move's price falls by the charge) |
| head to head, two chairs on against two off, both seatings, the same deals, `--lockstep` | `orzhov-aristocrats, izzet-spellslinger, mono-red-aggro, wubrg-dragons` and `mono-black-aristocrats, orzhov-aristocrats, simic-ramp, esper-control`, deals 8554000–007: on 16 / 32, **50.0% (Wilson 33.6–66.4%)**, Elo +0 (−118 to +118), 0 stalls. All 16 deals split: the same deck won both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | identical game for game (24 of 24) to the same build with the switch off: 13 / 24, 54.2% (35.1–72.1%), Elo +29, 0 stalls. Develop `4cada6539` (roll-up 117) |
| strength suite | 2736 / 2930, with the 2 new positions: one passes, and one is a known miss (#8557). 0 new misses |

The games show no difference. The windows are rare: 2 in this round's 24
games, on the one deck with a free outlet beside its commander. What the
change fixes is a clearly wrong decision, and it costs nothing in games or
the suite.
