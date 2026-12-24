# A counted draw after what it counts: Armorcraft Judge (#6655, S75)

`judged-f542c2b6-444-s3` (#6655's opening windows): under Grumgully, the
Generous, with Armorcraft Judge, Birds of Paradise and Elvish Mystic all
castable, the turn plan cast the Judge first (`Armorcraft Judge → Birds
of Paradise → Elvish Mystic`, +3.91) and drew one card. Cast after the
dorks, each entering with Grumgully's counter, it draws three. Neither
card declared what it does: the Judge's draw is counted at resolution,
and Grumgully's counter is a replacement.

- Armorcraft Judge declares `draws_counted: creatures_with_plus_one_counter`,
  a new count on #6593's seam, and Grumgully declares #6595's
  `creature_entry_counters: 1` (Rhythm of the Wild's field; the guard now
  accepts it on a card with a Replacement as well as a Static). Grumgully's
  counter skips Humans, the one case the field overstates.
- `Config.PlanCountedDrawsLast` (`plan_counted_draw.go`) orders a plan
  member whose draw counts the bot's creatures (`creatures`), or those
  with a +1/+1 counter, after the creature members that add to the count,
  and counts a creature whose counted draw reads its own counter (the Judge
  under Grumgully). Off in `heuristic-nocounteddrawslast`.

The frozen views of the 236 suite positions that hold either card now
carry its purpose, as a live view sends (additive, as the `help-opp`
re-capture was). Three known misses pass, and none is lost:
`judged-f542c2b6-444-s3` (plan: Birds of Paradise → Elvish Mystic →
Armorcraft Judge, +5.11), `judged-5e0944e9-1292-s1` (#6659: recast
Grumgully, then Hardened Scales, now that Grumgully's counters are priced
as its yield) and `judged-221bc386-580-s1` (Farseek over Voracious Hydra
for X=1, by +4.14 to +4.13).

Two more of #6655's opening windows close in the same change, neither by
a code change:

- `judged-479e2886-436-s2` (Lyra over Adeline on curve): the frozen view
  was captured before a live view sent a command-zone card's ability rows,
  so Adeline crossed as a 0/4 vigilance body. The 72 positions whose views
  hold Adeline without her rows now carry the rows and
  `power_counts_creatures` a live view sends since #6659 and #6723
  (additive). Adeline is cast, and no other position changes.
- `judged-479e2886-393-s1` (Arcane Signet over Birds of Paradise and Arbor
  Elf, no land in hand, two Forests): rounds 12 and 13 judged it arguable.
  Signet, then Birds with the Signet's mana, gives the same 4 mana next
  turn as the two dorks and keeps the Elf in hand. Its label now accepts
  either line and rejects only Mind Stone (colourless, so no Birds) and
  passing.

The suite goes from 901 to 906 of 1036 (develop `2908e671d`), and none is
lost; the pin goes from 455 to 456.

Measured 2026-12-21 UTC on develop `2908e671d` plus the change, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, both seatings of every deal, Wilson
95% intervals. The mixed tables are #3615 round 12's M1–M8 as explicit
`--tables` lineups. The head to head is the first submission's (develop
`2414d1280` plus the same code):

| run | tables | seeds | games | result | deal pairs (current / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocounteddrawslast` | curated C, mixed M6 (both hold gruul-counters) | 71000–71015 | 64 | 32 / 32, 50.0% (38.1–61.9) | 0 / 0 / 32 |
| against the pin, this change | mixed M1–M8 | 80000–80003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 14 / 7 / 11 |
| against the pin, develop, same deals | mixed M1–M8 | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 / 6 / 12 |

The head to head is noise: every deal split. Against the pin one game
changed winner (M5, seed 80001, second seating), on a table that holds
none of the changed cards; replayed alone twice with `--parallel 1`, that
deal gives the same winners and turns for both builds, so it is
run-to-run variation under `--parallel 2`. The change is kept for the
judged decisions it fixes, with no regression in the games or the suite.
