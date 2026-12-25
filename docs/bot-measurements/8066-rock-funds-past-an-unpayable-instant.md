# #8066: a rock before the activation, past an instant the activation strands

`Config.RockFundsPastUnpayableInstants` (`rock_funds_activation.go`; off is
`heuristic-without:RockFundsPastUnpayableInstants`). #7622's
`RockFundsActivation` keeps an activation ahead of a mana rock when an
instant or flash card in hand could be paid for after the activation alone
and not after both. It summed every instant in hand, so a three-mana Beast
Within kept the rock back even when one mana was left after the activation.
Now only the instant and flash cards that the mana left after the activation
alone could pay for count.

**The window.** data81's seed 8181300 (table `mkc-deadly-disguise,
lcc-blood-rites, blc-animated-army, otc-grand-larceny`), round 4,
heuristic3:

- Untapped: an Island and Perception Bobblehead.
- In hand: Talisman of Dominance and Beast Within.
- On offer: Skullclamp's equip {1} onto Thieving Varmint.

On develop, the bot equipped. The one mana left couldn't cast the Talisman,
and the cleanup discarded it. On the branch, the Talisman goes first, and
its mana pays for the equip.

All runs: develop `99ec60b66` (roll-up 80), lockstep, `--block-grace 0`,
turn budget 40, `GOMAXPROCS=1`, the `work/s82-cards` dump with its 35
`reversible_card` printings flattened and its art-series rows dropped.

| measure | develop | branch |
|---|---|---|
| data81's 24 games replayed (seeds 8181100–107, 8181200–207, 8181300–307) | — | 1 game differs: 8181300, the window above (same winner, turn 11 instead of 15) |
| head to head on vs off, two seats each, both seatings, rotation: `otc-grand-larceny, dsc-endless-punishment, mkc-deep-clue-sea, blc-animated-army` (8066000–015) and `mkc-deadly-disguise, lcc-blood-rites, blc-animated-army, otc-grand-larceny` (8066100–115) | — | 32 / 64, 50.0% (38.1–61.9); every pair split; all 64 games identical between the seatings; 0 stalls |
| `boteval strength --seeds 4` against the pin | 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split | the same, game for game |
| strength suite | 2593 / 2810 (pin 847) | 2593 / 2810 |

The window is rare: the switch decided one move in 24 games, and none in the
64 head-to-head games. It is kept because it removes a clearly wrong decision,
and nothing regressed. `TestMasteryLeavesTakeTheBaitsMana` now turns the
switch off in its "off" arm. With the switch on, Laser Screwdriver goes
before Mastery of the Unseen's {3}{W}, because Take the Bait's four mana
can't follow the activation alone. That is also the position's judged answer.
