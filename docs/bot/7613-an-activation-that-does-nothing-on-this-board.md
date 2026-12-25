# An activation that does nothing on this board (#7613, S75)

A row can declare the board on which it does nothing: `empty_when`
(`Purpose.EmptyWhen`). `Config.RefuseEmptyWhen` (on, `empty_when.go`)
prices such a row below the pass there:

- `without_combat`: it only makes its own source a creature until end of
  turn (Cactus Preserve, Mutavault, the Restless lands, Raging Ravine and
  its cycle, the Keyrunes; #7802 added six manlands). It is
  refused when the source is tapped, when no declare-attackers step (the
  bot's turn) or declare-blockers step (an opponent's) is left, when it
  entered this turn without haste, or when it is a creature already. A
  larger {X} on a creature keeps its price.
- `under_own_copy`: it makes its own source a copy (Lazav, the
  Multifarious). It is refused while the bot's activation of the same row of
  that source is on the stack: the older one resolves last and takes over.
- `on_noncreature`: it only puts +1/+1 counters on its target (Ozolith, the
  Shattered Spire). It is refused at a permanent that is no creature, no
  Vehicle and has no row that animates it.
- `without_hand`: it only draws, then discards as many (Geier Reach
  Sanitarium). It is refused with an empty hand, unless the bot's cards read
  its graveyard or pay for a discard.

`Config.MillNeedsPlan` (on, `mill_plan.go`) does the same for mana spent
milling an opponent. A row whose whole effect is "target player mills N"
declares `target_mills` (Nephalia Drownyard 3). At an opponent it keeps its
price when a card of the bot's own, in play, in hand, in the command zone or
in its graveyard, declares `mill_plan`; when two of those cards have a mill
row; or when the bot's repeatable mills and the opponent's own draws empty
that library within eight turns. A mill that costs no mana and a mill of the
bot's own library are left alone. `BaselineConfig()` turns both off.
