# A spell that leaves no blockers (#6610, S75)

Taunt from the Rampart ("goad all creatures your opponents control;
until your next turn, those creatures can't block") declared nothing, so
the kill search never counted the attack it opens: a 10/10 flying Anya
into a seat at 9 behind three flying chump blockers, and the bot cast
Havoc Eater (judged-c8901cf4-1735-s0). The card now declares
`Purpose.OpponentsCantBlock` (refused off the card), and with
`Config.CantBlockSpells` (on) such a spell is a piece of the kill search
whose line's attack meets no blockers. `BaselineConfig()` turns it off;
`heuristic-nocantblock` seats today's heuristic without it. Spells that
stop only some blockers (Falter's "creatures without flying") declare
nothing yet.
