# A return with a condition is priced with it (#8543, S75)

Victimize, Footsteps of the Goryo, Sheoldred's Restoration, Dose of Dawnglow
and Proclamation of Rebirth put creature cards from the graveyard onto the
battlefield, but on terms a bare `reanimates` leaves out, so they declared no
return. The cast was a mana-value proxy, and every plan that asks "does this
card reanimate?" said no. They now declare `reanimates` with `return_terms`
(`game.ReturnTerms`, additive).

A reader that doesn't know the terms must not count the return, so
`reanimates()` still says no for such a card. With
`Config.PriceConditionalReturns` (on, `conditional_returns.go`) these read them:

- **The cast.** The picks as a declared return is priced, except that a tapped
  one is no blocker this turn and one sacrificed at the end step is worth only
  what entering does (there is no haste to attack with). Victimize is charged
  the cheapest creature the bot would give up, by the price its own answer to
  the sacrifice prompt uses; with no creature to give up the cast is declined.
  Dose of Dawnglow is charged two -1/-1 counters outside the bot's main phase.
  Sheoldred's Restoration loses the life unkicked and gains it kicked.
  Proclamation cast for no target is declined by `RefuseUntargetedEmptyCast`
  (it declares `empty_when: "without_targets"`, as Finale of Promise does).
- **The plans.** Entomb and other cards put into the graveyard, a discard, fuel
  spent out of the graveyard, a card returned to hand or exiled, and a tutor.
  Each asks whether the terms can be met: a second creature card and a creature
  to sacrifice for Victimize, the mana value for Proclamation.
- **An opponent's spell on the stack**, less what the caster pays.
- **The blight prompt**, whose view doesn't say how many counters it puts.

Torrent of Souls stays undeclared. It returns the card only if {B} was spent on
its {B/R}, and which colour pays is settled after the bot prices the cast.

Off (`heuristic-without:PriceConditionalReturns`, and `BaselineConfig()`) the
view loses the declarations and the old prices stand. Measured in
[8543-returns-with-conditions](../bot-measurements/8543-returns-with-conditions.md).
