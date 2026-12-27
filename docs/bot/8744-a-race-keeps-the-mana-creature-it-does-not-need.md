# A race keeps the mana creature it does not need (#8744, S75)

`Config.RaceKeepsTappersHome` (`race_tapper_home.go`). Of the swings that
race, the bot sends the one that ends the game soonest, then the one with
fewer free kills in it and more damage now ([#6569](6569-no-race-hands-the-defender-a-free-kill.md)).
A creature the defender's block kills for free still went along when it
added damage now, as a Bear may. For a mana creature that price is wrong:
it is also its mana on every later turn, which the race does not count.

In bot228's seed 228300 Boreal Druid 1/1 joined three attackers for "9 now
+ 23 next turn" against 26 life. 8 + 23 already raced, and the seat's one
blocker, a 3/3, ate the Druid. The free-kill count could not see it: that
blocker had a free kill either way. The ranking even preferred the Druid,
because with its one point next turn's kill no longer rested on a single
attacker (#7413). In seed 228105 Birds of Paradise flew into Emeria Angel
beside a 16/16 Elephant that raced the last seat alone.

Now, once the swing is chosen, each attacker that has a {T} ability and
that a single blocker could kill and survive stays home when the swing
without it still races and ends as soon. These still go:

- a creature the race needs to get there;
- any attacker in a swing that kills this turn;
- one its own attack rewards (an attack trigger, an exert);
- one already declared.

Two blockers that kill it together are not counted. The attrition search
is unchanged, and so is the all-in push (#8733). `BaselineConfig()` turns
the switch off; `heuristic-without:RaceKeepsTappersHome` seats today's
heuristic without it.
