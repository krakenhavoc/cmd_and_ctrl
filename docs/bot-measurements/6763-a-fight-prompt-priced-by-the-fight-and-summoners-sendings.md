# A fight prompt priced by the fight, and Summoner's Sending's counter (#6763, S75)

Two of #6763's judged windows. `judged-e2dc5484-884-s0`: Grothama,
All-Devouring grants every other creature "whenever this creature attacks,
you may have it fight Grothama", and Valgavoth (a 5/5 attacking unblockably
in the air) said yes to the 10/8 and died. `Config.PriceFightPrompts`
(`fight_prompt.go`) answers the bot's own fight prompt by `fightValue`, the
price of a targeted fight. `judged-031e12fe-1316-s2`: Summoner's Sending
exiled a two-drop when an opponent's Grothama or Kykar would also have put
a +1/+1 counter on the Spirit. The exile now declares `exile_counter_at: 4`
(a new additive target-entry field), and `Config.PriceExileTokenCounter`
adds the counter to a pick of that mana value. The two strength views
holding a battlefield Sending carry the field as a live view sends it
(additive, no other field touched). Both windows pass and leave
`known-misses.txt`. `heuristic-freefights` seats both switches off.

Measured on `feat/bot-r11-judged20-1` (`959cc2a6b`, on develop `a27a19a08`)
plus this change, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-freefights`, the BLC precon table (Grothama in two decks, Summoner's Sending in a third) | 179000–179047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; deal pairs 1 / 1 / 46 split |
| `boteval strength --tables precon --seeds 4`, against the pin | 179600–179603 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14; pairs 7 / 6 / 11 |
| the same, on the base | 179600–179603 | 48 | 25 / 23, 52.1%; 46 of 48 games the same winner on the same turn (the two others, BLC 179601, split both ways) |

Strength suite: 1136 of 1302 against the base's 1134, the pin 505 on both,
no new miss. The games can't tell the two apart; the change is kept for the
two decisions it fixes.
