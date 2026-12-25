# A counter for a spell that touches the bot (#3615, S75)

A counter's target, an opponent's spell on the stack, is priced at the
flat `CounterValue`. With `Config.PriceCounterRelevance`
(`counter_relevance.go`) two spells are worth nothing to counter: one
that a pending item from another seat already targets (the counter
already on the stack takes it), and one whose every target is a
permanent or a player of a seat that is neither the bot nor the
spell's caster, which is one opponent's removal at another. A spell
with a target of the bot's, or of its caster's own (a pump, a
reanimation), or with no target (a creature, a wipe, a draw), keeps
the flat price. Before it, the curated decks spent half their counters
protecting a third seat, and once Counterspell went on top of the
bot's own Mana Drain. `heuristic-nocounterrelevance` turns it off in
the arena; `BaselineConfig` leaves it off.
