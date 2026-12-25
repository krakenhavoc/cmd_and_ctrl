# Token payoffs (#3165)

A row that pays for each creature entering under its controller's
control declares a `creature_enter_payoff` (landfall's fields, per
creature): Purphoros's 2 damage, Impact Tremors', Warleader's Call's,
Witty Roastmaster's, Molten Gatekeeper's and Agate Instigator's 1, and
the lifegain creatures'. A token maker declares `creature_tokens` (how
many of its `tokens` are creatures, so a Treasure does not count), or
`tokens_per_controlled`, a creature subtype whose count the bot controls
is how many it makes (Krenko, Mob Boss: X Goblins, counted from the view
at decision time). With `PriceTokenPayoffs` on (`token_payoff.go`):

```
creature tokens × (what the bot's own creature-enter payoffs pay per creature)
+ TokenWeight × the Goblins counted, for a tokens_per_controlled row
```

is added to a declared purpose's value, so Hordeling Outburst with
Purphoros out is worth three Goblins × 2 damage × three opponents more,
and Krenko's activation is priced by its Goblins instead of the flat
`ActivateBase`.

A creature spell's own entry fires the same rows. With
`PriceCastEnterPayoffs` on (`cast_enter_payoff.go`, #7317), a creature
cast is also worth what the bot's battlefield declares for a creature
entering: each `creature_enter_payoff`, and each `fires: creature_enters`
row's one firing (Guardian Project's card, The Great Henge's counter and
card, Tribute to the World Tree's card at power 3 or two counters below
it). The cards are priced together by `drawsValue`, and `draws_at_power`
reads the power the creature enters with, its declared entry counters and
an announced X included. Marauding Raptor's damage to the creature cast is
not priced. A creature whose enter trigger makes creature tokens declares
them on the card (Siege-Gang Commander's three Goblins), so each fires
`creature_enter_payoff` through `PriceTokenPayoffs` as well. Off, as the
arena's `heuristic-castenterflat`, a creature spell fires none of these rows.

A payoff limited to a creature type names it (`creature_subtype`), and
`PriceTypedEnterTriggers` (`typed_enter_triggers.go`, #7317) prices it in
the same loop when the card's type line has the type, and never for a
face-down cast. When the row's target entry `threatens` (Coercive
Recruiter's "another Pirate you control enters: gain control of target
creature"), it is worth the best `threatenValue` among the four most
powerful opposing creatures it can take, leaving out hexproof, shroud, any
protection and a ward the bot could not pay after the cast; a second such
row adds no second steal. Every other reader of `creature_enter_payoff`
(tokens, the kill search, amplifiers, opposing payoffs) skips a typed one,
since it does not know the entering creature's types. In #3615 judged31
(`judged-7edad8b7-1886-s0`) the bot cast Deeproot Historian beside its own
Recruiter, where Gemcutter Buccaneer, a Pirate, takes a 17-power Necrogoyf
for the turn. `heuristic-without:PriceTypedEnterTriggers` seats it off.

A search reads the same rows. With `SearchEnterPayoffs` on
(`search_enter_payoff.go`, #7317), a card searched for is also worth what
its entry and its declared creature tokens fire, when it comes soon: the
search puts it onto the battlefield, or the bot can pay its printed cost
at its next main phase with everything untapped and a land from hand
(sacrificed Treasures not counted). So with Purphoros out and the mana for
it, Goblin Matron takes Siege-Gang Commander over Krenko, Mob Boss. The
tokens' own bodies are not added, so a search with no such row on the
board picks as before. A look that puts a card into the hand is not
repriced. Off: `heuristic-without:SearchEnterPayoffs`.
