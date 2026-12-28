# A tap goes where it stops something (#7627, #7629, S75)

A trigger that only taps its target was priced as removal, since few of them say
"tap target creature" in the words the bot reads. Gustcloak Cavalier's tap went on a
Sludge Monster that was already tapped (`judged-560c3b2e-1817-s2`). A clause that
does nothing to its pick but tap it, or tap or untap it, now says so (`taps` on its
target entry). The registry reads it from the trigger's label
(`effects/tap_trigger.go`), so no card file declares it, and
`TestTapTriggersDeclareTheirTaps` holds the result to the printed cards both ways.

With `Config.PriceTapEntries` (`tap_entries.go`) such a pick is worth the block or
the attack it stops, and nothing on a noncreature or a creature already tapped. The
bot's own tapped permanent is worth untapping, and its own untapped one is not worth
tapping. When a free tap changes no attack the planner would make, a small share of
the creature's worth breaks the tie, at the player the bot is attacking or, before
attacks, the opponent lowest on life. A mode that only taps is worth its best pick,
so Retreat to Coralhelm scries when no tap does anything.

With `Config.OpenedAttackBeatsOthers` (`cant_block.go`) a tap or a "can't block"
before attacks counts only for what the attack it opens is worth over the best one
the bot already has at another player. Nomad Decoy had tapped a blocker before a
swing at a player with no creatures. Removal that opens an attack is priced as before.

With `Config.PriceEdictEntries` (`edict_aim.go`) an edict a trigger declares
(`sacrifices`: Archon of Cruelty) is aimed by what the player loses, as
`AimEdictsByLoss` aims one read from the label.

With `Config.SealsKeepForCreatures` (`seal_burn.go`) a noncreature permanent that
sacrifices itself for damage to any target, such as Seal of Fire, is not spent on the
face of a player it doesn't bring into reach.

Aggressive Biomancy declares its token copies (`makes_token_copy`), so
`CastCopiesReadLegends` stops it from copying a legend the bot already has (#8072).

`BaselineConfig()` turns the four switches off, and `heuristic-without:<switch>`
seats today's heuristic without one.
[Measurement](../bot-measurements/7627-taps-edicts-and-seals.md).

## Aetherstorm Roc, and a free tap after attacks (bot237)

Aetherstorm Roc's attack trigger builds its target when it triggers (`TargetsFrom`),
and its label names the energy payment, so the registry couldn't read its tap. A
declared target entry on such a row was refused at registration, so the pick was
priced as removal and went at an already-tapped Valgavoth
(`judged-d050f021-1135-s0`). The guard now takes a tap-only entry on a
`TargetsFrom` row, as it already took to-hand and cast-free ones. The Roc's row
declares it with `TapsItsTargets`, and `TestTapTriggersDeclareTheirTaps` lists the
Roc among the triggers printed after a payment.

With `Config.FreeTapNeedsBlock` (`tap_entries.go`), once attackers are declared a
free tap's small share goes only to a creature that could block one of the bot's
attackers. The flying Roc now taps the reach creature, not a bigger ground one.
Before attacks the share goes as it did.
[Measurement](../bot-measurements/7627-aetherstorm-roc-taps-what-can-block.md).
