# A flicker spares the teammate's creatures (#9691, S75)

At a Two-Headed Giant table the bot spent spare mana on Eldrazi Displacer ("Exile another
target creature, then return it to the battlefield tapped") at its teammate's attacker.
With `Config.TappedFlickers` (`tapped_flicker.go`):

- **The teammate's permanent** is priced as one of the bot's own. A token doesn't come
  back, so it costs what it is worth. Another permanent gains only what the flicker does
  for it: a save from an opponent's removal on the stack, or its enters trigger again.
- **A row that returns its pick tapped** is also a tap. It charges an untapped creature of
  the bot's team for the attack or the block it gives up. An opponent's untapped creature
  is worth what a tap of it stops, as in #9479, unless it is in combat or has an enters
  trigger to repeat.
- **An opponent's token** keeps its removal price.

Eldrazi Confluence's flicker mode is a spell: it spares the teammate's permanents, but its
tap is not priced.

`heuristic-without:TappedFlickers` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9691-a-flicker-spares-the-teammates-creatures.md).
