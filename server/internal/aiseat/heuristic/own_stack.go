package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_stack.go is #6750's Config.AbilitiesOnStack: an activation at a
// pick an ability already on the stack takes does nothing.
//
// A graveyard exile is a targeted mana sink, and sink_stack.go lets a
// targeted sink go while the stack is busy, since it may answer the item
// there. Priority comes back to the bot after each activation, with the
// same pick on offer at the same price, so the bot stacked one exile on
// another: in the round-11 self-play scan Scavenging Ooze's {G} exile
// went at one Cathar Commando 27 times in one opponent's upkeep (B 13101
// round 7), and at one Emeria Angel 21 times the next round. The first item
// exiles the card; every later one finds its only target gone and does
// nothing (CR 608.2b), its mana spent for nothing.
//
// The same holds for damage. stack_doom.go read only spells on the
// stack, so four of Walking Ballista's 1-damage pings went at one 2/1
// Firebrand Archer (C 13200 round 7), the first enough to kill it.
//
// With the switch on:
//
//   - a pick of a graveyard card that a stack item the bot controls
//     already targets is worth nothing: neither the denial nor the
//     +1/+1 counter ExileGrows promises, since only the first item's
//     exile happens;
//   - stack_doom.go's read of what the stack already does to a
//     permanent counts a pending activated ability's declared damage or
//     exile pick as it counts a spell's, so a ping after the one that
//     kills is worth nothing, and the one before it counts toward the
//     kill.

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

// stackItemRow is the source card and activated row of a pending
// activated ability, matched by the row's label (the item carries the
// label, not the row's index). The source may have left the battlefield
// since: Walking Ballista's last counter removed is a 0/0 in the
// graveyard, its ping still on the stack. Nil when neither is found.
func (st *state) stackItemRow(it *protocol.StackItemView) (*protocol.CardView, *protocol.ActivatedAbilityView) {
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return nil, nil
	}
	for i := range src.ActivatedAbilities {
		if row := &src.ActivatedAbilities[i]; row.Label == it.Label {
			return src, row
		}
	}
	return nil, nil
}

// rowTargetEntry is the declared entry for one pick of an activated row.
func rowTargetEntry(row *protocol.ActivatedAbilityView, slot int) *protocol.TargetPurposeView {
	return entryAt(row.Purpose, slot)
}
