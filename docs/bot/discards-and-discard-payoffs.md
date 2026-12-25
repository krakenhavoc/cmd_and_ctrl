# Discards and discard payoffs

With `DiscardCostByCard` on, a card discarded to pay a spell's cost
costs what that card is worth to the bot (`cardValue`, the price the
cleanup discard used before #2691), not a flat 1.20. A spare land late in
the game costs about 0.30. The bot's last land in hand, while it has
fewer than `LandsWanted` (5) sources, costs `LastLandDiscard` (1.00)
more. The enumerator offers one payment per combination of cards, so
the bot pays with the cheapest. Unexpected Windfall discarding a spare
land is cast. Discarding the only land in hand early, it is not.

With `DiscardCountsAllSources` (on, #7814, `discard_cost_sources.go`), both
"sources" above are the mana sources the bot controls, tapped or not
(`manaSources`), not the mana it has untapped right now. A bot that
tapped out in its main phase keeps its lands tapped through every
opponent's turn. Read off the untapped count, eight lands with two open
made a ninth land in hand a "wanted" one, and the last-land penalty
applied too. Thrill of Possibility pitching that Swamp was priced
−1.30, and it was cast once in 607 offers over data67's 32 precon games.
`heuristic-without:DiscardCountsAllSources` seats the old count.

With `AltDiscardByCard` (on, #7983, `alt_cost_discard.go`), a land an
alternative cost discards from hand (jump-start, retrace, Snag's Forest)
costs what an additional cost's discard costs (`discardCost`), not
`fuelValue`'s full card in hand on top. A spell keeps `fuelValue`: its
`cardValue` can be below the card in hand its own cast is charged, which
made Radical Idea pitch the Ponder that Arcane Bombardment wanted cast. Radical Idea's jump-start pitching
a spare land at 11 lands was −1.40 against Thrill of Possibility's +0.90
for the same discard. With Radical Idea's new `Draws: 1` declaration it is
+1.00. A jump-start is still not a leftover-window move, because it costs
a card as well as mana, so on an opponent's turn it waits for
`InstantThreshold`. `heuristic-without:AltDiscardByCard` seats the old
price.

With `DiscardKeepsHeldPick` (on, #7177), a removal card the window holds
for an opponent's turn (`hold_removal.go`) costs at least its best held
cast (`held_pick.go`'s `heldPickBest`) when a cost would discard it. A
held Lightning Strike at a 3/3 is not pitched to Windfall at its flat
0.60. `heuristic-discardsheld` seats today's heuristic with it off.

A triggered row can declare a `discard_payoff`. Mary Read and Anne
Bonny makes a Treasure for each Island, Pirate or Vehicle discarded,
and Marauding Mako takes a +1/+1 counter for any card. With
`PriceDiscardPayoffs` on, every discard of the bot's own card, whether
it pays a cost, answers a loot or happens at cleanup, costs `cardValue`
less what its payoffs pay:

```
TokenWeight × tokens
+ (Weights.Power + Weights.Toughness) × counters
+ DamageToOpponent × damage_each_opponent × live opponents
```

So with Mary Read out, the bot loots away the Island rather than the
Mountain.

A discard an opponent forces is priced by what the card does
(`discard_by_opponent.go`, ADR 0153 §5,
[#1861](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1861)). The
hand card's `discard_by_opponent` is declared by the catalog
(`battlefield`, `library` or `trigger`), never read from its name, and the
bot uses it only when the prompt's `source` is a spell or ability an
opponent controls. A `battlefield` card (Obstinate Baloth, Dodecapod) is
put onto the battlefield instead of the graveyard, so discarding it gains
`cardValue`: with a Baloth and a land in hand, an opponent's Mind Rot
makes the bot pitch the Baloth. A `trigger` card costs less by what its
`on_opponent_discard` row pays, in the units above (Metrognome's four
Gnomes are `4 × TokenWeight`). `library` is declared and not priced. The
bot does not hold a Baloth in hand to bait the discard.

A card that can turn itself into a card is a cheaper discard
(`SelfReplacingDiscards`, `self_replacing.go`, ADR 0126's amendment of
2026-10-12, [#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)).
The bot reads it from the hand card's `zone_abilities`: a `discard_self`
row whose cost is otherwise mana and whose declared purpose draws
(cycling) or tutors (typecycling, transmute). Discarding it spares the
mana cycling it would cost, so it costs `SpellPerMana` per mana of that
row less, and never less than the card cycling would find
(`Weights.Hand` per card):

```
min(price, max(Hand × cards, price − SpellPerMana × the row's mana value))
```

`price` is what the discard costs otherwise (`cardValue` for a cost,
`handKeepValue` for a discard the bot chooses). A 1/1 with cycling {2}
costs one card; a 6/6 with cycling {2}{G} keeps its price less 1.80. A
land is left alone: it is a land drop first. In the S66 review position
`do-not-windfall-away-the-last-land` Unexpected Windfall now prefers to
pitch Marauding Mako (+1.50) over Arcane Denial (+1.00).
