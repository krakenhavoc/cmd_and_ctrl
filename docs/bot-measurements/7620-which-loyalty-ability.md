# Which loyalty ability, and when (#7620, S75)

Two judged positions, two causes, three switches, all on in
`DefaultConfig()` and off in `BaselineConfig()`.

**`judged-bfd727c2-2471-s3`: now passes.** At 11 life against twelve
Soldiers and a 16/2 Storm-Kiln Artist, Garruk, Primal Hunter made a 3/3
(+0.90) and priced "draw four cards" at −1.80, because its last three
loyalty cost the whole planeswalker. `Config.SpendDoomedLoyalty`
(`doomed_loyalty.go`) gives a minus ability that cost back by the share of
the opponents whose next swing alone kills the bot through its blockers and
one more. The −3 is now +4.80. An ability whose effect the bot can't read
gets nothing back, so it still doesn't fire an unknown ultimate.

**`judged-f169e2ec-642-s2`: stays a known miss.** Kaito, Bane of
Nightmares spent two loyalty stunning Meren before combat (+2.93, the price
of removing her for good), with two attackers open at opponents who had
lost no life. Neither row said what it does. Two switches read what they
now declare:

- `Config.LifeLossDrawsAfterCombat` (`after_combat_rows.go`) counts the
  opponents who lost life this turn, off the log, for a row declared
  `draws_counted: opponents_lost_life`, and holds the planeswalker's
  activation for the second main phase when unblockable attackers will
  add to them.
- `Config.PriceStunRows` (`stun_rows.go`) prices a row declared
  `stuns_target` at a quarter of its removal price for each stun counter.

The position was frozen before those declarations, so the bot still stuns
there. With the two declarations stamped on its Kaito
(`TestKaitoWaitsForCombat7620WithHisRowsDeclared`), the bot passes
priority, the accepted answer: the stun is +1.57 and the draw after combat
+2.90. Kaito is the only card that declares either.

`loyalty_choice_test.go` has a board for each switch that fails with it
off, and boards where the planeswalker is kept: at 40 life, where one more
body stops the kill, and with no attacker to wait for.

Card dump with its `reversible_card` printings flattened, lockstep,
rotation, turn budget 60, Wilson 95% intervals. Head to head is two chairs
with the three switches against two without, each deal in both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| against `heuristic-without:PriceStunRows+LifeLossDrawsAfterCombat+SpendDoomedLoyalty`: atraxa-superfriends, dimir-ninjas, selesnya-tokens, golgari-reanimator | 7620000–7620007 | 16 | 8 / 16, 50.0% (28.0–72.0) |
| the same: dimir-ninjas, atraxa-superfriends, mardu-vampires, group-hug | 7620000–7620007 | 16 | 7 / 16, 43.8% (23.1–66.8) |
| both tables | | 32 | 15 / 32, 46.9% (30.9–63.6), Elo −22; pairs 0 / 1 / 15 split |
| `boteval strength --seeds 4` against the pin | 1000–1003 | 24 | 18 / 24, 75.0% (55.1–88.0), Elo +191 |

Strength suite: 2173 of 2637, 464 known misses where develop
`cdb6d8717` lists 465, no new miss; the pin passes 787.

What the games can't show: 32 games detect only a large change, so this is
no evidence of a gain, and a small loss is not ruled out. 12 of the 16
deals split and ended on the same turn in both seatings, so the switches
changed little there. The three were measured together, not
one by one, and how often each fired was not counted. The pin comparison
covers everything since the pin, not this change. The change is kept for
the Garruk position and the Kaito line above.
