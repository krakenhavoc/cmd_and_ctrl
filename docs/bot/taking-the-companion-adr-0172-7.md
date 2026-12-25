# Taking the companion (ADR 0172 §7)

A deck may reveal a companion that waits outside the game
([ADR 0172](../decisions/0172-companion-a-card-outside-the-game.md)). The
enumerator offers its special action (`kind: "companion"`, "Pay {3}: put
<name> into your hand (companion)") from the seat's own
`Player.Companion`, through the same per-card walk as a hand card's
foretell, so the timing (your main phase, empty stack) and the {3} are
the engine's own answer. The heuristic prices it as a known card drawn
(`valueOfCompanion`): `Weights.Hand`, plus a tenth of that per point of
the card's mana value. That is above the flat special-action price, so
the seat takes it with mana it would otherwise not use, and below a real
spell of the same size, so it does not skip a cast for it.

The companion stays available all game, so `Config.CompanionWaits`
(`companion_waits.go`, #6768) makes it wait when taking it now costs
something. Its {3} counts against a held answer's mana (`holdUp` looked for
the card in every zone but outside the game, and read the cost as unknown).
It is priced just below a cast that clears the window's bar and that the
open mana can't pay for beside it, so a Signet goes first on two or three
lands. It is worth nothing while the hand has no room: one more card would
be past the maximum hand size after the turn's land drop and a cast the
leftover mana pays for, and no surplus land is in hand to discard. Before
it, the bot took Jegantha into a hand of seven on turn 3 and discarded Path
to Exile, Swords to Plowshares or Lightning Greaves at that turn's cleanup.
`BaselineConfig()` turns it off; `heuristic-without:CompanionWaits` seats today's
heuristic without it. The model
tiers see every seat's companion in the board text, one
`companion (outside the game): <name>` line per seat that has one.
