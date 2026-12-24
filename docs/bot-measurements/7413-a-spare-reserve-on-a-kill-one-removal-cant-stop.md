# A spare reserve on a kill one removal can't stop (#7413, S75)

`Config.RaceSpendsSpareReserve` (`race_spare_reserve.go`; see
[bot.md](../bot.md#a-spare-reserve-goes-when-a-kill-rests-on-one-attacker-7413-s75)),
for #7413's second judged40 window, `judged-ed97f330-1181-s2`: a race of
a goaded Bird alone at a seat on 3 kept Rendmaw and Bolg home at 33 life.
Built on `feat/bot-r11-judged40-1` (its 13 positions and
`Config.RaceSendsFreeExtras`), measured on develop `3ded33523` (roll-up
45) plus the change. Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened; the two cube tables use
tapaudit11's `ta11c-*` decks (`work/tapaudit11-probe`), built into the
measuring binary only. Lockstep, rotation, `BlockGrace` off, turn budget
60, three games in flight.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-raceholdsreserve`, the curated tables | 2020100–2020115 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0; pairs 0 / 0 / 48 split |
| head to head, the cube tables ta11c-12-brg (Rendmaw, Bolg), -05-wb, -06-ur, -02-br and ta11c-12-brg, -03-rg, -08-wr, -18-wbr | 2020000–2020015 | 64 | 31 / 62, 50.0% (37.9–62.1), Elo +0; pairs 0 / 0 / 31 split, 1 drawn pair (two stalls, 2020004, the same on both sides) |
| `boteval strength --seeds 8` against the pin, develop `3ded33523` | 2020200–2020207 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73; pairs 8 / 3 / 13 |
| the same, the change | 2020200–2020207 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73; pairs 8 / 3 / 13, all 48 games the same winner, two won sooner (2020201 A turn 10 → 7, 2020202 B 11 → 10) |

The first version had no punisher check, and it gave 28 / 48 against the
pin. Curated 2020204 B flipped to the pin, one game at a time as well as
in the run. On turn 11 the race chose a bigger swing whose next-turn kill
was robust (22 now + 14 next, against 10 now + 18), and the third
attacker set off the opponent's Aurelia, the Law Above.
`attackPunisherGate` kept that attacker home, so the race went out half
declared. `swingPunished` now counts such a swing as fragile, and the
deal is back to develop's result. The curated head to head had 1 pair
to the switch-off side before that fix and none after.

**Suite.** `judged-ed97f330-1181-s2` passes (the bot adds Rendmaw: "2
now + 3 next turn ≥ their 3 life"). It leaves `known-misses.txt`, and
`TestRaceSpendsTheSpareReserveAtASeatOnThree` pins it with the switch
off as the failing side. The suite is 1779 / 2118 against judged40-1's
1778 (the pin 669 on both), with no new miss and no other position
changed. `judged-dc8e04b7-1840-s2` (#6724,
Drana) still agrees. With `FirstStrikeHitCounters` off it now also
agrees, because the race goes at the judge's seat, so its test turns
this switch off too. judged40-1's `TestRaceStillKeepsABlockableExtraHome`
keeps its guard on `RaceSendsFreeExtras` with this switch off.

Carried forward onto develop `30d304d08` and measured again:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-raceholdsreserve`: dsc-death-toll (Rendmaw), mono-red-aggro, gruul-counters, mono-white-weenie; mardu-vampires, mono-green-stompy, boros-voltron, dsc-death-toll; and the first curated table | 7413000–7413007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The two seatings of 23 of the 24 deals end on the same turn. The suite is
2053 / 2502 against develop's 2052 (the pin 750), with no new miss and no
other position changed.
