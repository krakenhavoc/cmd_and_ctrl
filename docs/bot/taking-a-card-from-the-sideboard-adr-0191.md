# Taking a card from the sideboard (ADR 0191)

A deck's sideboard is the cards the seat owns outside the game
([ADR 0191](../decisions/0191-a-sideboard-is-the-outside-the-game-pool.md)).
A wish or Extrapolate the Impossible asks the seat for them with a
`choose_cards` prompt that declares `choose_destination: "outside"`; the
enumerator offers `choose nothing` (when the card says "may") and every set
the engine accepts, so a pair with the same name is never offered. The
heuristic prices an answer as the cards it takes
(`valueTakenFromOutside`): each named card is worth its `cardValue` plus the
library-take floor, so the seat takes the best card rather than none. The
built-in bot decks have no sideboard, so the prompt only reaches a bot with
a deck someone built for it. The model tiers see their own sideboard in the
board text (`your sideboard (outside the game): …`) and an opponent's as a
count.

A pick that then casts or plays what it names (Spawnsire of Ulamog's free
cast, Wish; `choose_destination: "cast_free_outside"` / `"play_outside"`, #3955)
is priced as the same take, and the enumerator offers every card a permission
opens in the sideboard as a cast ("Cast Ulamog's Crusher from outside the
game") or a land play at every price the engine accepts. An "any number" pick
from the database also offers the whole suggestion list as one answer. The
heuristic finds a card it owns outside the game when it prices the cast, and a
free cast from outside costs it no card in hand.

Wish gives the seat a standing right to play one card chosen when it is
played. A seat whose pool is the card database is offered
`outside_play` ("Wish: name a card you own from outside the game to play this
turn", a `special_action`-kind move) while its sideboard is empty; the pick it
opens is answered like any collection pick, and the named card is then cast
as an ordinary move. A seat with a sideboard needs no such move: its cards
are cast directly.
