# An attacker whose own attack trigger mills the library short stays home (#8654)

2026-12-27 UTC, develop `ad95f922e` (roll-up 128) plus the branch. Switch:
`Config.AttackMillsKeepLibrary` (`attack_self_mill.go`, read only with
#7175's `MillsKeepLibrary`). Card data: the `work/s82-cards` dump with its
`reversible_card` printings flattened.

## What changed

Winter, Cynical Opportunist's "Whenever this creature attacks, mill three
cards" declared nothing, so the attack planner priced an attack at a library
of 3 as if the library could spare anything. In data123's seed 12270302
(round 14) dsc-death-toll attacked with her for 2 damage, milled all three
and lost to its next draw at 39 life. Her row now declares `Fires:
self_attacks, SelfMills: 3`, as do the other mandatory attack mills of their
controller in the catalog: Kagha, Shadow Archdruid (2), Screaming Phantom (1)
and Diviner of Mist (4). An optional one (World Shaper, Hedge Shredder)
declares none: its confirm is the may-mill answer's. With the switch on, an
attacker whose declared attack mill leaves the library under the
`MillsKeepLibrary` floor stays home unless the attack sets up a kill of the
seat it attacks (`lethalPush`), and the attack planner picks again without
it, as #7563's `AttackDrawsCheckLibrary` does for an attack draw.

## Games

| measurement | develop | this branch |
|---|---|---|
| data123's 24 four-seat precon games replayed (seeds 12270100–12270603, lockstep, rotation, 40 life, Planechase on T3 and T6) | — | **23 of 24 identical** |
| seed 12270302, dsc-death-toll (the Winter seat) | wins at turn 15 at 29 life | wins at **turn 13 at 65 life** |
| head to head on T3 (`dsc-death-toll, blc-animated-army, lcc-ahoy-mateys, m3c-tricky-terrain`, Planechase), two seats on and two off, then the seats swapped, seeds 21440000–015 | — | on 16 / 32 games (50.0%, Wilson 33.6–66.4); **15 of 16 deals identical in both seatings**, the same deck won all 16 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, Elo +58 | **identical game by game** (24 of 24) |
| strength suite | 2760 / 2956 | 2760 / 2956, 0 new misses |

Replayed with the decision log, 12270302's Winter seat held her at libraries of
28, 27 and 14 (each attack window twice). The floor there is the library
clock's (#6790): dsc-death-toll mills itself about 12 cards a turn, so two
turns of it is about 25 cards, and an attack for 2 damage that takes three more
is held. Where a kill is on, she attacks: one hold re-picked a two-turn race
without her.

The switch rarely fires: it needs a declared attack mill and a library within
a few cards of the floor. The games show it removes a clearly wrong attack
and costs nothing elsewhere; they can't show a win-rate change.
