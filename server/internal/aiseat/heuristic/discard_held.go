package heuristic

// discard_held.go is Config.DiscardKeepsHeldPick (#7177): a
// removal card the bot holds for an opponent's turn is not a free
// discard.
//
// hold_removal.go keeps instant removal in hand while its pick waits for
// an opponent's turn, and held_pick.go notes the best such cast per card
// (st.heldPickBest). The discard a spell's additional cost names was
// still priced at the card's flat value (cardValue: SpellPerMana a mana),
// so a rummage outbid the hold and threw the held card away. Playing
// mono-red-aggro against the pin, today's seat cast Unexpected Windfall
// discarding Lightning Strike (+0.52) while the Strike was held at a
// Bladegriff Prototype (+3.12), in M1 151013 B turn 5 and M8 151013 B
// turn 5, and Seize the Spoils discarding Abrade (+0.50) while Abrade
// was held at Olivia, Opulent Outlaw (+2.28), in M1 151012 B turn 9.
//
// With the switch on, such a discard costs the card's best held cast,
// what the hold keeps it for. A card with no held cast this window is
// priced as before.

// heldPickValue is the best held cast of the card id this window, or 0.
func (st *state) heldPickValue(id string) float64 {
	if b, ok := st.heldPickBest[id]; ok && b.value > 0 {
		return b.value
	}
	return 0
}
