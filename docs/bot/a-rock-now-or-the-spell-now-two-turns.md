# A rock now or the spell now: two turns

Sometimes this turn's mana pays for a rock or for the spell the plan
wants, but not both. Arcane Signet (+0.80) against a two-drop (+1.59)
on two lands is the usual case. When the mana deficit is open, the bot
then compares two lines over this turn and the next
([amendment of 2026-10-09](../decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-a-rock-against-a-spell-over-two-turns)):

- the rock now, then the best set next turn's mana buys with the rock on
  the battlefield;
- the spell now, then the best set next turn's mana buys without the
  rock.

Next turn counts at `PlanNextTurnDiscount` (0.75) of this turn. Next
turn's mana is every mana source the bot controls, plus one land if it
holds one, plus whatever this turn's casts leave behind. If both lines
cast the same cards over the two turns, the spell goes first. The rock
goes first only when its mana lets next turn buy more, such as a
four-drop a turn early. Only the bot's hand, command zone and its mana
are read. Nothing about the opponents is simulated.
