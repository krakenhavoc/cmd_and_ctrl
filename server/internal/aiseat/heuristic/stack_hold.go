package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// stack_hold.go is #6691's Config.HoldRemovalThroughStack: held instant
// removal is released by an opponent's stack item only when the item
// picks the removal's own target.
//
// #6596 held instant creature removal for an opponent's turn and
// released it whenever anything of an opponent's was on the stack, on
// the premise that the removal "may answer what is there". In 30
// decision-logged games most such casts answered nothing on the stack:
// Go for the Throat in response to a fetch land's search, Swords to
// Plowshares at Mulldrifter in response to its own draw trigger, Chaos
// Warp at Emeria Angel in response to Dragonlord Atarka's cast, which
// left nothing for Atarka once it resolved. Killing a creature does not
// counter a spell or an ability that is already on the stack (CR 113.7a);
// what it can stop is an item that needs the creature to be there: an
// Aura, an Equipment's attach, a pump or a protection spell on it, a
// fight. So with the switch on, the stack releases a held cast only when
// an opponent's item targets one of its picks. Everything else keeps it
// for the windows #6596 lists: the end step before the bot's turn, a pick
// in combat with the bot, or an attack it opens. An opponent's creature
// spell is a reason to wait, not to fire: it may be the better target
// once it resolves.

// opponentTargetsOnStack reports whether an opponent's spell or ability
// on the stack targets the permanent id.
func (st *state) opponentTargetsOnStack(id string) bool {
	return st.opponentItemTargets(id, func(*protocol.StackItemView) bool { return false })
}

// stackReleasesRemoval is opponentTargetsOnStack for held removal `card`
// at its pick: an Equip that gives it no reason to go now is left out
// (equipIsNoReason, #6719), and for a card with a sweep so is an item one
// opponent aims at another opponent's permanent (rivalItemIsNoReason,
// #10393).
func (st *state) stackReleasesRemoval(cfg Config, card *protocol.CardView, id string) bool {
	return st.opponentItemTargets(id, func(it *protocol.StackItemView) bool {
		// #10393 (stack_hold_rival.go): nor, for a card with a sweep, is
		// a rival's item at another opponent's permanent.
		return st.equipIsNoReason(cfg, card, it) || st.rivalItemIsNoReason(cfg, card, it, id)
	})
}

// opponentItemTargets reports whether an opponent's stack item that skip
// does not leave out targets id.
func (st *state) opponentItemTargets(id string, skip func(*protocol.StackItemView) bool) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || skip(it) {
			continue
		}
		for _, t := range it.Targets {
			if t.ID == id {
				return true
			}
		}
	}
	return false
}
