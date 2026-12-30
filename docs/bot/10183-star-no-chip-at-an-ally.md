# At a Star table, no chip attack at an ally of convenience (#10183, S75)

ADR 0252 §6 has the bot attack an ally only with a lethal swing at a racing ally, or once
the aggression rotation turns to that ally after three ineffective turns into its enemies'
blockers. The attack pricer didn't follow: `StarAllyWeight` scaled the threat, but an
undefended ally still priced "undefended … free damage" above zero. In data172's 40 Star
games the bot declared 96 attacks at an ally that wasn't racing, 54 of them "free damage"
at +0.03 to +0.81 (seed 17230201 round 4: Y'shtola, Night's Blessed at an ally while its
enemies sat at 38 and 40). That damage wins the bot nothing.

With `Config.StarAllyChipAttacks` (`star_ally_chip.go`) `bufferSafeMoves` drops every
attack at an ally of convenience (both of its own enemies still in) unless that ally is the
aggression rotation's focus or the attacker's own attack triggers price above zero, so the
creature stays home. A racing ally (`StarRacingAllyWeight`), planeswalker and battle
attacks, and every other table are unchanged.

`heuristic-without:StarAllyChipAttacks` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/10183-star-no-chip-at-an-ally.md).
