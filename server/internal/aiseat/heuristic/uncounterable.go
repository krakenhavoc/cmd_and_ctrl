package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// uncounterable.go is #7027's Config.PriceUncounterable: a counter aimed
// at a spell or ability that can't be countered does nothing (CR 101.2:
// "can't" wins), so it is not cast.
//
// In the data18 round (53106 B, turn 48) the bot answered a Supreme
// Verdict ("This spell can't be countered") with Counterspell, then
// Arcane Denial, then An Offer You Can't Refuse, each priced at the
// sweep it would stop (+12.47). All three resolved and did nothing; the
// Offer also gave the Verdict's caster two Treasures, and the Verdict
// took Atraxa. The stack item's view already says so: cant_be_countered
// (#1553), read from the engine's one gate.
//
// The wire carries no oracle text for a single-faced card, so a counter
// is read the way cardTargetValue reads it: a pick that is a spell or an
// ability on the stack, whose declared entry does not copy it
// (copy_value.go). With the flag:
//
//   - such a pick at an uncounterable item is worth nothing
//     (cardTargetValue), whatever the item would do to the bot;
//   - a cast whose every pick is such a pick is declined
//     (uncounterableDeclined), since what is left of its price is the
//     card's own floor and its riders, which help the countered spell's
//     controller (Arcane Denial's draws, the Offer's Treasures).
//
// "Can't be countered by blue spells" (a colour-restricted mark) is not
// on the wire and is not read here.

// stackItemCantBeCountered reports whether the stack pick id, a spell's
// card or an ability's item, is marked as unable to be countered.
func (st *state) stackItemCantBeCountered(id string) bool {
	if c := st.stack[id]; c != nil {
		if it := st.spellItemOf(c); it != nil {
			return it.CantBeCountered
		}
		return false
	}
	if it := st.stackItem(id); it != nil {
		return it.CantBeCountered
	}
	return false
}

// uncounterableDeclined reports a cast whose every pick is a counter
// aimed at an item that can't be countered: legal, and a card thrown
// away. entryOf is the cast's declared entry for a pick; an entry that
// copies the pick is not a counter.
func (p *Policy) uncounterableDeclined(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) bool {
	if !p.cfg.PriceUncounterable || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" || !st.stackItemCantBeCountered(t.ID) {
			return false
		}
		if e := entryOf(t); e != nil && e.Copies {
			return false
		}
	}
	return true
}
