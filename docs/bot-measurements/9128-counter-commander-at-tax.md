# A counter at a commander spell at its tax (#9128, S75)

bot253's counterspell audit counted 95 counters. 13 of them went at an opposing
commander spell, priced at the commander's whole body times the seat boost.
Counterspell went at Tatyova three times at +7.42, Mana Drain at Y'shtola at
+12.30. The bot's removal prices the same commander, once it has landed, at
`commanderRemovalValue`: min(body, 2 × CommanderTax + DamageToOpponent × power
+ one engine turn).

- **heuristic** `Config.CounterCommanderAtTax` (`counter_commander_tax.go`):
  **off** in `DefaultConfig` and `BaselineConfig`. With it on, a counter at
  an opposing commander spell runs the body through `commanderRemovalValue`.
  The body is what `counterThreatOf` already counts: an Aura's grant, an edict
  engine's take and, under `CounterReadsYield`, the yield of its rows. The
  boost and the keep bar stay the same as the removal's. So a counter and a
  kill spell aimed at one commander get one price. On:
  `heuristic-with:CounterCommanderAtTax`.

## Unit position

`TestACounterAtACommanderSpellIsPricedAtItsTax`: a vanilla 5/5 commander for
five, at full hands. With the switch off it is countered, and with it on the
counter is kept. The same 5/5 that is not a commander is countered either way.

## Games

On develop `6a22a272c`, with the `work/s82-cards` dump. `boteval strength
--current heuristic --baseline heuristic-without:CounterCommanderAtTax`, run
with the switch on in `DefaultConfig`. Seeds 3412000–3412007, lockstep,
rotation, both seatings:

| table | games | switch on wins | 95% CI |
|---|---:|---:|---|
| esper-control, izzet-spellslinger, mono-blue-artifacts, wubrg-dragons | 16 | 8 | 28.0–72.0% |
| izzet-spellslinger, simic-ramp, atraxa-superfriends, jund-landfall | 16 | 8 | 28.0–72.0% |
| esper-control, simic-ramp, mono-red-aggro, golgari-reanimator | 16 | 7 | 23.1–66.8% |
| **all** | 48 | **23 (47.9%)** | **34.5–61.7%**, Elo −14 |

Deals won by the same policy in both seatings: 1 for the switch, 2 against, 21
split. 0 stalls. The strength suite is 2841 / 3028 with 0 new misses.

**Why it is off.** The result is inside noise and leans slightly against. This
matches bot253's prototype, which barely changed play. A capped 3/3 commander
is 2.9, and 4.35 at the leader's 1.5 boost, so it still clears the 4.0 bar at
full hands. So the switch mostly drops counters at big vanilla commanders.
Whether that is right is the owner's call on #9128: the rule above, or a
counter that also credits the turn's mana and the cast or entry triggers it
stops. The games can't show whether one policy counters better in the 13 casts
that started the issue, because 48 games hold only a few of them.
