package heuristic

// own_stack.go is #6750's Config.ExileOnceOnStack: a graveyard exile at
// a card the bot's own stack item already targets does nothing.
//
// A graveyard exile is a targeted mana sink, and sink_stack.go lets a
// targeted sink go while the stack is busy, since it may answer the item
// there. Priority comes back after each activation (CR 117.3c), with the
// same pick on offer at the same price, so the bot stacked one exile on
// another: in the round-11 self-play scan Scavenging Ooze's {G} exile
// went at one Cathar Commando 27 times in one opponent's upkeep (B 13101
// turn 7), and at one Emeria Angel 21 times the next turn. The first item
// exiles the card; every later one finds its only target gone and does
// nothing (CR 608.2b), its mana spent for nothing.
//
// With the switch on, a pick of a graveyard card that a stack item the
// bot controls already targets is worth nothing: neither the denial nor
// the +1/+1 counter ExileGrows promises, since only the first item's
// exile happens.

// ownStackTargets reports whether a stack item the bot controls targets
// the card or permanent id.
func (st *state) ownStackTargets(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID == id {
				return true
			}
		}
	}
	return false
}
