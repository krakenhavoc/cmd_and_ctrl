# A target that leaves by itself is worth the turns it has left (#9465, S75)

With `Config.TargetsPriceLifespan` (`lifespan_target.go`, one line in
`cardTargetValue`) an opposing permanent with vanishing or fading is priced, as a
target, by how many more of its controller's turns it is there for, out of four.

- **Vanishing** sacrifices it as the last time counter comes off, so one counter means
  the next upkeep. **Fading** sacrifices it when there is no counter to remove, so one
  counter means the upkeep after.
- Its controller's turn under way counts while its attack is to come.
- The keyword is read off `ability_rows`, which are the abilities it has now. A permanent
  that lost them stays, and keeps its price. Fading's upkeep trigger is listed there
  since this change.

It keeps its price in combat with the bot, when its controller's next attack kills the
bot, and when it is the one blocker between the bot's attack and a kill.

It doesn't read a card that puts time counters back on itself (Soultether Golem,
Lavacore Elemental), so it takes that one to leave sooner than it may. The bot's own
vanishing creatures are priced as before.

`heuristic-without:TargetsPriceLifespan` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9465-a-target-that-leaves-by-itself.md).
