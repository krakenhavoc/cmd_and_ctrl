# A team pump is priced once it is paid for (#7697, S75)

`Config.FinishersCountPayment` (`finisher_payment.go`; off =
`heuristic-without:FinishersCountPayment`). In data59's 104 all-heuristic 1v1
games, Overrun was cast 29 times, and in 7 of them nothing attacked that turn.
Three casts counted the Llanowar Elves or Druid of the Cowl whose mana paid for
Overrun as attackers (seeds 7820007 and 7820311, turn 4: the cast left no
creature to attack with). Four kept the 1.80 mana-value proxy with nothing to
swing (7820000, 7820207, 7820214, and 7820211 with no untapped creature).

With the switch, when the untapped lands, rocks and pool can't pay the mana
cost, the mana creatures that must tap are left out of the pumped team. That
applies to the attack gain and to the lethal check. The ones left out are
those whose pumped attack is worth least. A team-pump sorcery that declares
nothing else (or such an instant before attackers in the bot's own turn), and
whose pump adds no attack and no kill, is worth nothing in place of the proxy.
That covers every such sorcery after combat.

A first version left the proxy out whenever the pump was the only thing priced.
It had two faults:

- It left the proxy only before combat, and replaying data59's seeds moved 10
  Overruns to the postcombat main phase, where they did nothing.
- It took the proxy away from a pump that adds an attack, and that lost the
  suite's `finisher-lethal-d97e91d9-1266-s0`. There, Terastodon and Goreclaw
  swing into a seat on 6. The lethal check misses that kill, and the proxy
  plus the attack is what casts Overrun.

The kept version keeps the proxy beside a pump that adds an attack.

Measured on develop `d8554028c` (roll-up 58) with the change: lockstep,
`GOMAXPROCS=1` per game (#7387), `--block-grace 0`, 20 life, turn budget 40.
Decks are `standard-overgrowth` and `standard-goblin-rush` from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Intervals are Wilson 95%.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against the switch off, each deal in both seatings: overgrowth / goblin-rush | 7822000–7822079 | 160 | |
| the same: overgrowth mirror | 7822200–7822279 | 160 | |
| the same: goblin-rush / overgrowth | 7822400–7822479 | 160 | |
| **head to head, all** | | 480 | **241 / 480, 50.2% (45.8–54.7), Elo +1; pairs 2 / 1 / 237 split** |
| data59's Standard seeds replayed, all-heuristic: develop | 7820000–023, 7820200–215, 7820300–315 | 56 | 29 Overrun casts, **7** with no attack after |
| the same on the branch | | 56 | 25 Overrun casts, **1** with no attack after |
| `boteval strength --seeds 8` (curated) against the pin: develop | 1000–1007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 11 / 3 / 10 |
| the same on the branch | | 48 | identical: every game the same winner on the same turn |

The remaining no-attack cast (7820311 turn 6) tapped one of three Druids of the
Cowl, as it had to. The pump priced two 4/6 tramplers into three small
blockers, and the attack step then held them home, so that is an attack
decision. The other changed replays are the same games until an Overrun is
held for a later turn.

Strength suite: 2217 of 2664 on develop and on the branch, the same misses (pin
796). The games can't tell the switch from noise: Overrun is one card in one
deck, and most of its casts were already right. It is kept because it removes a
clearly wrong cast (the card spent with no attack) with no regression in the
games or the suite.
