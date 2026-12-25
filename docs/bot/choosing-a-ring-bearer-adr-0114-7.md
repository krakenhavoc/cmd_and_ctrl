# Choosing a Ring-bearer (ADR 0114 §7)

When the Ring tempts a bot seat that controls two or more creatures, it
owes a `ring_bearer` prompt (one creature is chosen by the server). The
enumerator offers one move per creature, labelled `choose your
Ring-bearer: choose Ring-bearer <name>`, and the prompt always has an
answer: it is only asked with candidates, and the submit re-check
refuses only a creature that has gone, leaving the rest open.

The heuristic gives the Ring to the creature that attacks hardest: the
highest power, then one that can attack this turn (untapped, not
summoning sick), then the current Ring-bearer, which costs nothing to
keep. A creature the Ring's "is legendary" would put into the legend
rule against a same-named legendary permanent the seat already controls
goes last. The same price orders the pool before the enumerator's cap
(`legal.Options.OrderRingBearer`, the `aiseat.RingBearerOrderer` hook,
forwarded through every wrapper like the two above), so on a wide board
the best candidates are the ones offered.

The cleanup discard to hand size has the same kind of hook (#6592):
`aiseat.DiscardPricer`, threaded in as `legal.Options.OrderDiscard`,
prices each card in hand and the enumerator orders the hand cheapest to
keep first before it spends its twelve subsets. Without it a discard of
three from ten held the hand's first two cards in every subset offered,
whatever they were. The heuristic's price is the one its discard score
already used (`handKeepValue` less `discardPayoff`,
`heuristic/discard_order.go`), so the first subset offered is the one it
scores highest. `Config.OrderDiscards`, off in the arena's
`heuristic-nodiscardorder`.

A library search has one too (#8154): `aiseat.SearchOrderer`, threaded in
as `legal.Options.OrderSearch`, ranks the candidates of the seat's own
search before `MaxExpansionPerSource` cuts them. Lands are folded by name,
so a basic-land search is never cut, but a search that can find any card
was: bot108's Entombs, Vile Entombers, Buried Alives, Survivals and Razaketh
tutors saw 12 or 13 cards from libraries of 25 to 91, in library order, and
in 15 of 18 the card the bot prices highest was not on the list. The
heuristic ranks each candidate by the price of taking it alone
(`choiceValue`, `heuristic/search_order.go`), so the cut keeps what the
pick would choose. `Config.SearchOrderByPick`; off is
`heuristic-without:SearchOrderByPick`, and the pinned heuristic has no hook.

A cast's payment has one more hook (#6677, #6678): `aiseat.ManaKeeper`,
threaded in as `legal.Options.KeepManaSources`, chooses which of the
seat's mana sources the cast leaves untapped. See [Which sources pay for
a cast](6677-which-sources-pay-for-a-cast.md).

The model tiers see the Ring in the board text: one `emblem:` line per
emblem, the Ring with its count ("The Ring (tempted 3 times): …"), and
a `Ring-bearer` tag on the creature. Legendary and the evasion reach the
evaluator through the effective type line and the block refusals, with
nothing new. The Ring's other three lines (ADR 0114 PR 3) are ordinary
triggers the seat controls: the loot's discard is the usual discard
prompt, and the end-of-combat sacrifice and the life loss ask nothing.
