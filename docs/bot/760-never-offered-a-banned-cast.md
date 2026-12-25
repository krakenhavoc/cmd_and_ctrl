# Never offered a banned cast (#760)

The announce-time cast gate (`game.CastGateLocked`) is called once per
candidate cast in `castMovesForCard`, and it is the SAME function
`CastSpell` refuses with. A bot under a Rule of Law that had already
cast a spell would otherwise be offered the cast, refused, and offer
it to itself again on the next decision — the stall that shared
predicates exist to prevent. The view's `cant_cast` stamp is the third
reader of the same answer, so the human client greys exactly what the
bot is not offered.
