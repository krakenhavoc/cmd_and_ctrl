# A looked-at removal is worth what it would remove (#7147, S75)

Five judged windows still named #7147 after it closed. Four of them were
captured before the server sent what they turn on, so each was replayed on a
copy with today's fields added:

| window | on the frozen view | with what a live view sends now |
|---|---|---|
| `judged-8faad35d-1174-s1` (Dig Through Time) | Reliquary Tower | Thermo-Alchemist, the accepted pick, with no change to the bot (`ReadLookPurposes`, #7411) |
| `judged-79e6a8b4-1785-s2` (Path to Exile's basic) | Forest | Mountain, the accepted pick, with no change to the bot (`search_dest`, #7184) |
| `judged-879cd731-1569-s1` (Dragonlord Ojutai) | Welcoming Vampire | Stroke of Midnight, the accepted pick, with the switch below; Welcoming Vampire without it |
| `judged-391e1346-1611-s3` (Dragonlord Ojutai) | Esper Sentinel | still Esper Sentinel, not Pongify |
| `judged-85ef7b58-1866-s3` (Dig Through Time) | Negate and Treasure Cruise | the same; it needs a plan against Sheoldred |

`Config.LookWantsAnswer` (`look_answer.go`; off is
`heuristic-without:LookWantsAnswer`) prices a removal spell in a look into
hand by the best permanent it could remove, while the hand holds no removal
for it. The server stamps `legal_targets` on a look's options for it.
Pongify still loses because Aurelia is a commander, capped at 3.84 as a
removal target since its owner recasts it, and the 3/3 it gives back costs
3.48.

The frozen views stay as captured, so all five stay known misses. Their seeds
(371501, 371603, 840507) no longer reach the windows.
(#7623 later gave all but `judged-79e6a8b4` today's fields, and those four
pass.) `TestLookPicks7147Positions` pins the first and third rows, each
failing with its switch off. Strength suite: 2161 of 2635, as on develop, with
no new miss.

Measured on develop `639a9ca08` plus the change: lockstep, `BlockGrace` off,
turn budget 60, two chairs on the switch and two without it, both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| azorius-counters, izzet-spellslinger, orzhov-aristocrats, boros-voltron | 7147000–7147015 | 32 | 17 / 32 |
| azorius-counters, izzet-spellslinger, otc-most-wanted, mkc-revenant-recon | 7147100–7147115 | 32 | 15 / 32 |
| both | | 64 | 32 / 64, 50.0% (38.1–61.9); deal pairs 1 / 1 / 30 split |

The games cannot see the change: a look with removal in it is rare. So 12
more games (7147200–7147211, the two tables in turn, every chair with the
switch) were logged. 48 looks into hand offered a card with targets, and the
switch changed 3 picks, all Dragonlord Ojutai's:

| turn | with the switch | without it | why |
|---|---|---|---|
| turn 6 | Path to Exile | Esper Sentinel | Niv-Mizzet, Parun and Olivia across the table, no removal in hand |
| turn 5 | Swords to Plowshares | Stroke of Midnight | one mana against three, and no body given back |
| turn 11 | Path to Exile | Dawn's Truce | Drana and Veyran across the table, no removal in hand |

It is kept because it removes clearly wrong picks and loses nothing measured.
