# A fog or a wipe the bot has seen in an opponent's hand (#9262, S75)

Part of the #8362 look-ahead series, under ADR 0247 §3: the bot reads what
its seat has legitimately been shown, and nothing else. The view keeps only
the cards of another seat's hand that this seat knows (`keepKnownInHandZone`),
each with `KnownByYou` set. Before this change only a seen counterspell
(`counter_known.go`), a seen burn or loop half (`one_draw_lethal.go`,
`one_draw_win.go`) and a block's seen trick (#9257) were read. Three plays now
read a seen fog or wipe too, each behind its own switch, on in `DefaultConfig`
and off in `BaselineConfig`:

| switch | file | what it reads |
|---|---|---|
| `AttackReadsSeenFog` | `seen_fog.go` | `lethalPushAs` reads no all-in swing at a seat as a kill while the bot has seen a fog in that seat's hand (`plainFog` or `fullShieldSpell`: Holy Day, Moment's Peace, Teferi's Protection) that is instant speed and that the seat's open mana pays for, colour by colour. The swing is then priced like any other attack, with the crack-back and the reserve. |
| `ShieldHoldReadsSeenWipe` | `seen_wipe.go`, `holdup.go` | The shield hold's wipe chance for a seat is `seenWipeShare` (0.75) when the bot has seen a wipe in its hand that the seat's mana pays for on its turn. Seen cards that are not a castable wipe come out of the count that `holdWipeHand` (3) is measured against, so a hand the bot has seen whole, with no wipe in it, carries no wipe risk. |
| `CastReadsSeenWipe` | `seen_wipe.go`, `moves.go` | A permanent spell's cast is charged `seenWipeShare` of its board value times the share the seen wipe removes of it (`sweepRemoves`, with X at the seat's mana less the cost). The largest charge over the opponents applies. A creature then waits in hand rather than joining the board the wipe takes. |

A wipe counts as "castable on the seat's turn" when its mana cost, with X at
zero, fits in the mana that seat's permanents make in a turn (`manaSourcesOf`),
colour by colour, since the seat untaps before it casts a sorcery. A fog counts
only against open mana, since it has to be cast during the bot's combat.

The fair-play tests (`seen_wipe_internal_test.go`) never read a hand card
without `KnownByYou` (even one that carries its name and purpose), a library of
named wipes and fogs, another seat's hand, or the bot's own hand.

#9457 ([9457-seen-removal-flash-and-fog-race.md](9457-seen-removal-flash-and-fog-race.md)) adds seen instant removal aimed at
an attacker the kill counts on, a seen flash blocker, and the race no longer
counting this turn's damage into a seen fog.

Measurement: [`../bot-measurements/9262-a-seen-fog-or-wipe.md`](../bot-measurements/9262-a-seen-fog-or-wipe.md).
