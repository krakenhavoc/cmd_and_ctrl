package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_spell_pick.go is #7629's Config.OwnSpellTakesPick: removal is not cast
// at an opposing permanent a spell of the bot's own on the stack already
// targets.
//
// The bot held Stroke of Midnight while its own Mystic Confluence waited to
// return Temple Altisaur to hand, and cast it at the Altisaur
// (judged-8f8ac39a-1745-s0). stack_doom.go reads what the stack already
// removes from a pick's declared entry, and the wire sends no chosen mode's
// purpose for a spell on the stack, so a modal spell's pick counted as open.
//
// The bot chose that pick to harm it, and gets priority again once the spell
// resolves, with the removal still in hand if the permanent is still there.
// So a plain removal pick there is worth nothing, as a cast's second pick of
// one permanent is (wasted_targets.go). Two picks stay open: one the pending
// spell declares only damage, a pump or a change until end of turn for, which
// may not remove it, and one an opponent's item on the stack is about to put
// out of the spell's reach (savedOnStack).

// ownSpellTakes reports whether a spell of the bot's own on the stack takes
// opposing permanent id.
func (st *state) ownSpellTakes(cfg Config, id string) bool {
	c := st.bf[id]
	if !cfg.OwnSpellTakesPick || c == nil || (c.Controller == st.me && !st.ownItemDooms(c)) || st.savedOnStack(c) {
		return false
	}
	return st.ownSpellAt(id)
}

// ownSpellAt reports whether an instant or a sorcery of the bot's own on the
// stack targets permanent id with an effect a second removal adds nothing to.
func (st *state) ownSpellAt(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "spell" {
			continue
		}
		if st.targetCountered(i) {
			// bot241 (doom_targeted_counter.go): a counter above it
			// takes it off the stack first.
			continue
		}
		if card := st.stack[it.SourceCardID]; card == nil || isPermanentSpell(card) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID == id && restackPick(st.ownItemEntry(it, ref)) {
				return true
			}
		}
	}
	return false
}

// savedOnStack reports whether an opponent's item on the stack puts c out of
// reach of the bot's targeting.
func (st *state) savedOnStack(c *protocol.CardView) bool {
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.Controller != st.me && st.itemShields(it, c.InstanceID) {
			return true
		}
	}
	return false
}

// itemShields reports whether stack item it declares that it gives its pick
// id hexproof, shroud or protection, or phases it out.
func (st *state) itemShields(it *protocol.StackItemView, id string) bool {
	for _, ref := range it.Targets {
		if ref.ID != id {
			continue
		}
		e := st.ownItemEntry(it, ref)
		if e == nil {
			continue
		}
		if e.PhasesOut {
			return true
		}
		if e.Pump == nil {
			continue
		}
		for _, k := range e.Pump.Keywords {
			switch k {
			case "hexproof", "shroud", "protection":
				return true
			}
		}
	}
	return false
}
