# Putting a card onto the battlefield, and giving up a permanent (#2680)

A `choose_cards` prompt over the bot's own hand is scored as a discard:
an answer is worth what it leaves in hand. "You may put a land card from
your hand onto the battlefield" (Uro, Eureka Moment, Growth Spiral and
the other users of `PutFromHandOntoBattlefield`) is not a discard, so
that prompt says where the card goes: `choose_destination` is
`battlefield`, or `battlefield_tapped` for the "tapped" rider. With
`PricePutsFromHand` on (`puts.go`), each candidate is worth what keeping
it is worth, and the named one adds what it brings onto the
battlefield: a land is `ManaSource` (`TappedManaSource` when it enters
tapped) plus the ramp premium while the bot has fewer than `RampWantCap`
sources, 0.3 of that after, plus its colour fit; any other permanent is
what casting it would be worth. Every put is taken, and the land the
hand wants most is the one put.

With `Config.PutSeesZeroBody` (judged32), a creature card whose body is
all X counters (printed toughness 0 and an {X} in its cost: Walking
Ballista, Hangarback Walker) is worth minus what keeping it is worth when
put: it enters with X = 0, a 0/0 that dies at once (CR 704.5f), the same
test `exile_put.go` reads for Winter's put (`entersDeadWithoutX`).
Before, it was priced as its cast at X = 0, so Kodama of the East Tree
put a Walking Ballista (+6.30) over Prairie Stream (+5.18) and over
nothing (+4.05) (`judged-efde2bcc-1483-s0`). `heuristic-putzerobody`
turns it off; `BaselineConfig` leaves it off.

An `own_permanents` pick (a karoo's "return a land you control to its
owner's hand", Lotus Field's sacrifice, annihilator) had no rule at all:
every answer scored 0 and the enumerator's order chose. With
`PriceOwnPermanentPicks` on, a fixed-count pick gives up the permanents
worth least to keep: their `permanentValue`, with a land counted once
per mana it makes and its ability rows added. So a karoo returns a
tapped basic, not itself and not an untapped land. A pick whose count
is the chooser's ("sacrifice any number of lands", or Tragic
Arrogance's own leg, where what is named is kept) has no sign the rule
can read, and keeps the enumerator's order.

The engine queues every such leg without an `Of` as `own_permanents`,
whoever controls the candidates, so Benthic Anomaly's "choose one of
those creatures to copy" over the opponents' creatures was priced as
giving one up, and the bot copied the weakest (Anger over Omo, Queen of
Vesuva, precon 54501 B T5, #7085). With
`Config.PriceForeignPermanentPicks` (`foreign_picks.go`) a pick naming a
permanent the bot does not control never gets the give-up price; a
prompt that copies what it names is worth what the copy would be (the
named permanent untapped, unharmed and nobody's commander), so the best
is copied; any other such pick keeps the enumerator's order.
`heuristic-noforeignpicks` turns it off.
