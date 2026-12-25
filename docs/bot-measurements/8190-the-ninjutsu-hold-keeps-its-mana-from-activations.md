# The ninjutsu hold keeps its mana from activations (#8190, S75)

`Config.NinjaHoldKeepsActivations` (`ninja_hold.go`, `activationSpendsNinjaHold`;
off is `heuristic-without:NinjaHoldKeepsActivations`). Found by data90 (#3615):
24 all-heuristic four-seat precon games on develop `7a1829317` (roll-up 88),
seeds 9090000 + 100·*t* + *g* (*t* = 1–3, *g* = 0–7), `--rotate --lockstep
--block-grace 0`, turn budget 40, 40 life, `--oracle-text`, `GOMAXPROCS=1`,
decision log `all`.

## The miss

`HoldNinjas` (#6879) and `NinjutsuKeepsMana` (#8146) hold a Ninja's cast,
and every other cast that would leave too little for its ninjutsu, until
after combat. An activation was never held. With every cast set aside, the
window's take was the best activation, and a mana sink came once nothing
else cleared its bar. Seed 9090102, round 9 (`mkc-deep-clue-sea`, seat 2): at
10 life, with Gonti in the command zone and Diluvian Primordial, Fallen
Shinobi and Orochi Soul-Reaver in hand, the bot equipped Winged Boots
(+0.90) and animated Cactus Preserve twice (+0.50). It then declined to
attack and had one mana left for its second main phase. It died the next
round.

In data90's games, 8 seat-turns held a cast for ninjutsu and took an
activation instead. 6 of them ended with neither the ninjutsu nor the held
casts (9090102 rounds 5, 6, 8 and 9; 9090305 rounds 5 and 11). In the other
2 (9090101 rounds 5 and 9) the activation was a `{1}` equip, and the
ninjutsu still happened.

## The rule

In the window where `holdsNinja` held a cast, an activation that costs mana
waits when what it leaves no longer pays the cheapest held ninjutsu, or no
longer pays the window's best held cast and that cast is worth more than
the activation. It is applied to the window's take and to its sink, beside
`takeSpendsHeld` and `sinkSpendsHeld`. The second main phase holds nothing,
so the activation is offered there with what is left.

## Measurement

| run | games | result |
|---|---:|---|
| data90's 16 logged windows (8 seat-turns, plus Laurine's goad on 9090300) replayed | — | 9 change to the hold's pass: all 3 Cactus Preserve animations, 4 of the 6 Bloodforged Battle-Axe and Skullclamp equips on 9090305, Winged Boots' second equip on 9090102 round 8, and a `{1}` Skullclamp equip on 9090101 round 5. 7 stay: four `{1}` equips, one Battle-Axe equip and Perennial Behemoth's unearth, whose leftovers still pay the ninjutsu and the held cast, and Laurine's goad, where nothing is held |
| head to head, two `heuristic` vs two `heuristic-without:NinjaHoldKeepsActivations`, `mkc-deep-clue-sea, otc-most-wanted, dimir-ninjas, lcc-blood-rites` (seeds 9090500–515) and `mkc-deep-clue-sea, otc-most-wanted, blc-animated-army, otc-grand-larceny` (9090600–615), both seatings, develop `7a1829317` | 64 | switch on 32 / 64, 50.0% (Wilson 38.1–61.9); deals won by the same policy in both seatings on / off / split 1 / 1 / 30; 26 of 32 deals had the same deck win on the same turn in both seatings |
| `boteval strength --seeds 4` (curated, `work/s82-cards` dump with its 35 `reversible_card` printings flattened) against the pin `7f9090ce8b6f`, develop `2c87f1d54` (roll-up 89) and the branch | 24 each | identical game for game: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 6 (5 / 1) / 6 split, 0 stalls |
| strength suite | — | develop 2630 / 2848; branch 2631 / 2849 (the new `judged-0e7ff5f9-1817-s2` passes), 0 new misses |

**Verdict:** kept. It is noise in games, because the window is rare, and it
removes a clearly wrong decision.
