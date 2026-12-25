# A first equip where it stays (#7864)

`Config.FirstEquipAtRest` (`attach_host.go`'s `attachRestShortfall`,
`equip_move.go`'s `equipRestsOn`, `attach_pick.go`; off =
`heuristic-without:FirstEquipAtRest`). A first equip, and an Equipment's own
attach trigger outside combat, are priced against the best host the #2449 move
rule leaves the Equipment on. A host it would be moved off again has the second
equip (0.1 plus 0.2 per mana of the equip cost) taken off its gain. The best
host it stays on keeps the flat price.

## Windows

Found by bot61's audit of every Equipment and Aura attach in 24 all-heuristic
games on develop `f3af525c1` (roll-up 66): the bot equipped one creature and
moved the same Equipment in the next window, paying the equip twice. Rebuilt as
unit tests (`heuristic/first_equip_rest_test.go`).

The 602 logged windows of those games that offered an equip, re-decided with
the switch on and off: 5 change.

| game (seed), seat, turn | off | on |
|---|---|---|
| 7862000, seat 2, turn 6, postcombat | Sword of Fire and Ice onto Inspiring Overseer 2/1 (then {2} more onto Aurelia) | onto Aurelia, the Law Above |
| 7862000, seat 2, turn 7 | Hero's Blade onto the Phyrexian Germ (then {4} more onto Aurelia after combat) | onto Aurelia |
| 7863004, seat 2, turn 8 | Sword of the Animist onto Shark 4/4 (then {2} more onto Dragon Elemental) | onto Dragon Elemental 7/7 |
| 7863004, seat 3, turn 8 | Sword of Feast and Famine onto Monk 4/4 (then {2} more onto Loyal Warhound) | onto Loyal Warhound 8/6 |
| 7861004, seat 2, turn 6 | Bonesplitter onto a 1/1 Human token | onto Adeline, Resplendent Cathar 7/4 |

## Rebuilt on develop `99ec60b66` (bot92, 2026-12-25)

bot61's branch was RETURNED on #6980: on top of #7669's `PriceHostTriggers`,
`TestTheFirstEquipReadsTheHostsTrigger` failed, because the rest rule charged
Mage Slayer and Sword of the Animist on the creature that can attack (the move
rule would have taken them off it onto a bigger, summoning-sick creature). The
rebuild adds `triggerHoldsHost` to both rules: before the bot's attack an
Equipment whose row waits on its host's attack or combat damage stays on a host
that can still fire it this turn. `TestMageSlayerStaysOnTheCreatureThatCanAttack`
(aiseat) covers the move.

Head to head on develop `99ec60b66`, the same table and seeds as below (bot61's),
lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn budget 40, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened:

| table | seeds | games | switch on won | 95% interval | pairs on / off / split | same |
|---|---|---:|---:|---|---|---:|
| boros-voltron, mono-white-weenie, otc-quick-draw, blc-animated-army | 7864000–031 | 64 | 32 (50.0%) | 38.1–61.9% | 0 / 0 / 32 | 29 |

0 stalls, 0 draws. `boteval strength --seeds 4` against the pin, develop
`99ec60b66` and the branch: identical, 16 / 24, 66.7% (46.7–82.0%), Elo +120,
pairs 5 / 1 / 6, every game the same winner on the same turn; the suite is
2593 / 2810 on both.

## Games (bot61, develop `f3af525c1`)

All-heuristic four-seat games, two seats with the switch and two without, then
the same deals with the seats swapped. Lockstep, rotation, `--block-grace 0`,
`GOMAXPROCS=1`, turn budget 40, develop `f3af525c1` (roll-up 66), cards from the
`work/s82-cards` dump. "Same" counts the deals with the same winning deck on
the same turn in both seatings.

| table | seeds | games | switch on won | 95% interval | pairs on / off / split | same |
|---|---|---:|---:|---|---|---:|
| boros-voltron, mono-white-weenie, otc-quick-draw, blc-animated-army | 7864000–031 | 64 | 32 (50.0%) | 38.1–61.9% | 0 / 0 / 32 | 31 |

0 stalls. The equip a double equip wasted was rarely the mana that decided a
game, so the games can't show a difference; the change removes a clearly wrong
decision (an equip paid twice in one main phase).

## Strength (bot61)

`boteval strength --seeds 8` against the pin (`7f9090ce8b6f`), on develop
`f3af525c1` and on the branch: identical. Both are 31 / 48, 64.6% (50.4–76.6%),
Elo +104, pairs 11 / 4 / 9, and every game has the same winner on the same
turn. The suite is 2365 / 2754 on both.
