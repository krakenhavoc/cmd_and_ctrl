package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_relevance.go is #3615's Config.PriceCounterRelevance: what a
// counterspell is worth by what the spell it counters would do to the
// bot.
//
// cardTargetValue prices every opponent's spell on the stack at the flat
// CounterValue. In a four-seat game most spells are not aimed at the
// bot, and a counter spent on one of them is a card spent to protect
// another opponent. The curated-deck logs for pass 4 had it in five of
// nine counters cast: Mana Drain on an Anguished Unmaking at a third
// seat's creature, then Counterspell on the same Unmaking while Mana
// Drain was still on the stack; Negate and An Offer You Can't Refuse on
// a Despark at a third seat's permanent; Fierce Guardianship on a
// Naturalize at a third seat's Oblivion Ring.
//
// Two cases are priced at nothing, and every other spell keeps
// CounterValue:
//
//   - a spell another pending item already targets from a seat other
//     than its controller: the counter already on the stack takes it,
//     as stack_doom.go reads removal on removal;
//   - a spell whose every target is a permanent or a player of a seat
//     that is neither the bot nor the spell's controller: removal one
//     opponent aims at another. A spell with a target of the bot's, or
//     of its own controller's (a pump, a reanimation, a protection
//     spell), or no target at all (a creature, a wipe, a draw) is
//     priced as before.

// counterIrrelevant reports whether countering the spell whose card is
// on the stack as id gains the bot nothing.
func (st *state) counterIrrelevant(id string) bool {
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		if st.view.StackItems[i].SourceCardID == id && st.view.StackItems[i].Kind == "spell" {
			item = &st.view.StackItems[i]
			break
		}
	}
	if item == nil {
		return false
	}
	// A counter already pending at it.
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it == item || it.Controller == item.Controller {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID == id {
				return true
			}
		}
	}
	if len(item.Targets) == 0 {
		return false
	}
	for _, ref := range item.Targets {
		seat := ""
		switch ref.Kind {
		case "player":
			seat = ref.ID
		default:
			c := st.bf[ref.ID]
			if c == nil {
				// A card on the stack, in a graveyard or in exile:
				// not read here.
				return false
			}
			seat = c.Controller
		}
		if seat == "" || seat == st.me || seat == item.Controller {
			return false
		}
	}
	return true
}
