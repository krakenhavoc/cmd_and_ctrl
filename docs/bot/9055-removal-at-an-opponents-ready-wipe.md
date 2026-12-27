# Removal at an opponent's ready wipe saves the bot's board (#9055, S75)

In bot247's game (seed 24700205, round 14), the bot held Beast Within and had six
creatures and Millikin. An opponent's Nevinyrral's Disk had just entered tapped,
beside seven lands. The bot cast its commander a third time, and the Disk took the
whole board the next round. Removal at the Disk was priced as removal of an artifact
with no power.

**The rule.** With `Config.RemovalStopsReadySweep` (`ready_sweep_removal.go`), removal
at such a permanent is worth at least what its wipe would cost the bot: the bot's
share of the board, less what the wipe takes from the opponents. This is a floor. A
higher price stays.

The floor holds only when all of these are true:

- **The wipe is ready next turn.** Its controller has the mana sources or the loyalty
  for it, and its turn comes before the bot's.
- **It can't be used now.** An untapped Disk beside an untapped land is fired in
  response to the removal, and the wipe still resolves without the Disk (CR 113.7a).
  The time to remove it is while it is tapped, or while its controller has no mana up.
  A loyalty ability and a sorcery-speed row are never a response.
- **The wipe helps its controller.** Nobody fires a wipe that costs them more than it
  takes.

A wipe that takes only "mana value equal to" its counters (Ratchet Bomb) is skipped.
The view says it takes every nonland permanent, and it takes only a few.

Instant removal at a creature with such a wipe (Magus of the Disk) is not held for an
opponent's end step, because the wipe can come first.

`BaselineConfig()` turns it off. `heuristic-without:RemovalStopsReadySweep` seats
today's heuristic without it.
