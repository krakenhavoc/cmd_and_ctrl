# The teammate's permanents under the bot's own triggers (#8643)

**`Config.TeamTriggerLosses`** (`aiseat/heuristic/team_trigger_losses.go`; without
it: `heuristic-without:TeamTriggerLosses`) carries
[TeamLosses](8521-the-teammate.md#the-teammates-losses-data119-8595-8596-8597) to the
bot's own triggers. It applies at every table with teams on the wire: Two-Headed
Giant, Emperor and Archenemy.

TeamLosses made the cast and activation paths read the teammate's permanent as the
bot's own. The pick of a trigger, and the enters removal a cast is credited with,
still asked "is it mine?" of the controller alone. judged104's arena games on
develop `7a5b0cf71` caught two cases:

- **A destroy trigger.** At an Emperor table (seed 10410000, turn 9), Loran of the
  Third Path's "destroy up to one target artifact or enchantment" destroyed the
  teammate emperor's Arcane Signet at +0.40. The bot's own artifacts were priced
  −1.00 ("a destroy loses our own"), because `splitOwn` (`destroy_targets.go`)
  split off only the bot's own. It now splits off the teammate's too, and so does
  a stun trigger's `splitOwnStuns`.
- **An exile trigger.** At a Two-Headed Giant table (seed 10400003, turn 3),
  Oblivion Ring's enters exile took the teammate's Izzet Signet. An exile
  trigger's pick went to the generic `targetsValue`, where every permanent on the
  bot's side is the flat `OwnPermanentTarget` (+0.40, a pump's price). The
  teammate's Signet and its commander tied, and the index chose. Now
  `exileTriggerOwnValue` prices the pick of the bot's own or the teammate's
  permanent at what losing it costs, so a forced pick takes the cheapest and any
  opponent's permanent beats it. A trigger whose text returns what it exiles (a
  flicker), or exiles "you control", is left alone. This part also reaches a
  free-for-all table, where an Oblivion Ring could take the bot's own Signet over
  an opponent's permanent priced under +0.40.

`enterRemovalValue` (Ravenous Chupacabra) and `enterDestroyValue` (Loran) credit
a cast only with the other team's permanents.

**The cast.** That Oblivion Ring was cast at the bare enchantment's price
(+1.50), because the card declares no enters purpose. `forcedOwnExileCost` now
charges a cast whose enters trigger must exile a permanent ("target", not "up
to", not "an opponent controls") when every permanent of the kinds its text
names is the bot's own or the teammate's: the cheapest of them, the one the
forced pick then takes. With an opposing permanent to take, or none at all, the
cast is priced as before.

The games that measured it are in
[8643-the-teammates-permanents-under-the-bots-own-triggers.md](../bot-measurements/8643-the-teammates-permanents-under-the-bots-own-triggers.md).
