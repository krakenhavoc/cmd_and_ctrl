# Mana on a counted resolution (#4980)

Soulbright Seeker's "{R}: Target creature you control gains trample
until end of turn. If this is the third time this ability has resolved
this turn, add {R}{R}{R}{R}." declares the trample as a benefit on its
target and `resolution_mana: {resolution: 3, mana: "{R}{R}{R}{R}"}` on
the row, and the view stamps that row with `resolved_this_turn`, the
engine's own count (`Game.ResolvedThisTurn`, the one the card reads, per
object). The policy adds the row's activations still on the stack, which
have not resolved yet, so the move on offer is resolution
resolved + pending + 1.

With `PriceResolutionMana` on (`resolution_mana.go`; on by default), an
activation on the way to that resolution, or the one that makes it, is
priced in the bot's own main phase when the rest of the run can be paid
from its untapped mana and pool, the mana added is more than the run
still costs, and the hand and command zone can spend more mana after the
run than without it (a subset sum of their mana values, colours not
counted). It is then worth `SpellPerMana` (0.60) for each mana they can
spend after it, in place of the trample's price, and it is not a mana
sink (`SinkManaLast`): the run only adds mana, so the casts follow it.
With three Mountains and a four-drop in hand the bot activates the Seeker
three times and casts the four-drop. Anywhere else (another player's
turn, a run it cannot pay for, mana the hand cannot spend, an activation
past the third) the row is the trample grant it is for every other card,
and a repeat on a creature that has trample is below a pass. An instant
the mana could pay for outside a main phase is not priced.

It ships on because the position tests show it adds value only where
the mana comes back and is spent. No arena deck holds the Seeker, so no
arena run measured it. `heuristic-noresolutionmana` turns the price off
in the arena.
