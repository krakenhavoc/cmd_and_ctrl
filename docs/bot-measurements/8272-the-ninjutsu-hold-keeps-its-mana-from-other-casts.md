# The ninjutsu hold keeps its mana from other casts (#8272, S75)

`Config.NinjaHoldKeepsCasts` (`ninja_hold_casts.go`, `castSpendsNinjaHold`,
read for the window's take and the turn plan in `heuristic.go` and for
`holdUp`'s line in `holdup.go`; off is `heuristic-without:NinjaHoldKeepsCasts`).
Found by bot129 (#3615): 24 all-heuristic four-seat games on develop
`c07379fcd` (#8257, after roll-up 92), three tables of 8, seeds 12900000,
12901000 and 12902000 + *g*, `--rotate --lockstep --block-grace 0`, turn budget
40, `GOMAXPROCS=1`, decision log `all`, `--pressure`, the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened. Tables:
`azorius-counters, esper-control, mardu-vampires, jund-landfall`;
`golgari-reanimator, dimir-ninjas, selesnya-tokens, otc-most-wanted`;
`mkc-deadly-disguise, m3c-creative-energy, m3c-eldrazi-incursion, lcc-veloci-ramp-tor`.

## The miss

`NinjutsuKeepsMana` (#8146) holds a precombat cast that would spend a held
Ninja's ninjutsu mana. `NinjaHoldKeepsActivations` (#8190) kept that mana from
activations. A cheaper cast that left the ninjutsu cost payable was still made,
alone, as the turn plan's first member or as `holdUp`'s line, and it could spend
the held cast's mana.

Seed 12901000, game `15519579`, round 10, seat 1 (dimir-ninjas): at 14 life
under seat 0's Avenger of Zendikar and twelve Plants, Kindred Dominance (+65.77)
was held. The plan Silver-Fur Master → Ledger Shredder (+6.56) was cast. The bot
didn't attack, had 2 mana in its second main phase, and the Plants killed it the
next turn.

## Measurement

| run | games | result |
|---|---:|---|
| the 694 logged own-turn precombat windows that offer a ninjutsu, replayed | — | 20 change, in 7 games. 18 change to the hold's pass, keeping the held cast's mana: Kindred Dominance (+65.77) over the plan above; Shredder, Shadow Master (+6.40) over Lightning Greaves (+0.50); Wan Shi Tong for X=8 and X=9 over two plans worth +1.46 and +2.66; Infernal Grasp at Avenger of Zendikar (+72.71) over Propaganda and Deadly Dispute; Stroke of Midnight over Nashi. 2 change to a Higure, the Still Wind activation, a mana sink, over Shredder (+6.40) and Kaito, Bane of Nightmares (+4.60) |
| head to head, two `heuristic` vs two `heuristic-without:NinjaHoldKeepsCasts`, `golgari-reanimator, dimir-ninjas, selesnya-tokens, otc-most-wanted` (seeds 8272100–115) and `dimir-ninjas, azorius-counters, mardu-vampires, jund-landfall` (8272200–215), both seatings, branch on develop `c07379fcd` | 64 | switch on 32 / 64, 50.0% (Wilson 38.1–61.9); deals won by the same policy in both seatings on / off / split 0 / 0 / 32; 20 of 32 deals had the same deck win on the same turn in both seatings; 0 stalls |
| `boteval strength --seeds 4 --parallel 1` (curated) against the pin `7f9090ce8b6f`, develop `c07379fcd` and the branch | 24 each | identical game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls |
| strength suite | — | 2644 / 2856 on both on `c07379fcd`; after the rebase onto `e1d2fdc80` (roll-up 93 + #8276, #8262, #8279), 2657 / 2858 on both, 0 new misses |

**Verdict:** kept. The games can't tell it from noise, because the window is
rare and every deal split, and they show no regression. It removes a clearly
wrong decision: a cast worth less spends the mana of a held cast worth more. The
two sink activations remain a small cost. `NinjaHoldKeepsActivations` holds a
sink only while it leaves the held cast unpaid, and Higure's `{2}` didn't.
