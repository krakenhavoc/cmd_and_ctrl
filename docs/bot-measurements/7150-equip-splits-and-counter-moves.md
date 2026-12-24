# An equip that frees an attacker, and a counter moved to where it doubles (#7150, S75)

Two of #7150's judged windows where the bot passed over a free activation.
Each switch is on in `DefaultConfig` and off in `BaselineConfig`.

- `PriceCounterMoves` (`counter_move.go`): Benevolent Hydra's counter moved
  onto another creature is priced by the counters that end up there.
  `judged-74f7d0ea-983-s3` (onto Primordial Hydra) goes from -0.85 to +4.05.
- `EquipSplitsKill` (`equip_split.go`): before combat, a move of an Equipment
  between two of the bot's creatures is judged by the attack planned with it
  on each, when one of the attacks kills a seat. `judged-8f93164a-1548-s1`
  (Skullclamp from Aurelia onto Puresteel Paladin for {0}) goes from -1.00 to
  +5.40.
- `TrimCountsLethalCombat` and `MarginReadsAnswerMana` (`lethal_push.go`): two
  corrections to the attack planner that the second window needs. With either
  off, the planner sends Aurelia after the Paladin's kill whatever the
  Paladin wears. The first counts a double striker's committed damage twice.
  The second sends no margin at a defender whose only open mana is one {C}:
  that seat's untapped source was Labyrinth of Skophos.

The first build missed `judged-4c5ab242-1357-s2`, a position develop passes. It
moved a Skullclamp onto a 6/6 for damage when a 1/1 would have died to it for
two cards. A move that adds no kill now gives way to that equip
(`ClampKillsFirst`, #7146), and the position passes again.

Lockstep, rotation, turn budget 60, Wilson 95% intervals. The head to head is
two chairs with all four switches on against two with all four off, every deal
in both seatings, on develop `b065351226` plus the change.

| run | seeds | games | result |
|---|---|---:|---|
| head to head: boros-voltron, gruul-counters, mono-white-weenie, golgari-reanimator | 7150700-7150715 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0 |
| the same: gruul-counters, boros-voltron, izzet-spellslinger, simic-ramp | 7150700-7150715 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0 |
| both tables | | 64 | 32 / 64, 50.0% (38.1-61.9), Elo 0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 8` against the pin, first build on develop `bb5e82b693` | 1000-1007 | 48 | 25 / 48, 52.1% (38.3-65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same on develop `bb5e82b693` | 1000-1007 | 48 | 25 / 48; all 48 games the same winner on the same turn |

Strength suite on `b065351226` plus the change: 2492 of 2756, the pin 825, no
new miss. The two positions above left the known misses.

The games show no strength difference and cannot: the plays are rare. In the
head to head only one deal of 32 even ended on a different turn in its two
seatings. The judged positions and the unit tests are the evidence. The pin run
was not repeated after the Skullclamp correction, which only withholds moves.

Not covered: a first equip that would make a kill, an Equipment that grants
protection or "can't be blocked", and a counter moved in response to something
on the stack.
