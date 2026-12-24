package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_own_stack.go is #7671's Config.ActivationWaitsForOwnStack: on
// the bot's own turn, an activation that costs mana waits while the stack
// holds only the bot's own items and resolving them first can only help it.
//
// CastWaitsForOwnStack (cast_own_stack.go) left activations alone, because
// a sacrifice in response to the bot's own trigger can be its point. Two
// kinds of row have no such point, and the bot took both early:
//
//   - a row whose targets are all cards in the bot's own graveyard. Hall of
//     Heliod's Generosity put The Eldest Reborn on top of the library in
//     response to the bot's own Redress Fate, which returns it to the
//     battlefield (judged-4e0f3401-2616-s0), Phyrexian Reclamation paid for
//     a second card with its first activation still to resolve
//     (judged-59d8b5d2-1788-s3), and Lazav, the Multifarious became one copy
//     in response to becoming another, which then overwrote it
//     (judged-5beb7d33-1551-s3). What resolves may want the card where it
//     is, or undo the row, which is on offer again afterwards;
//   - a row that makes creature tokens, while an item of the bot's adds
//     mana or draws cards, the two things that hold a cast. Wolfwillow
//     Haven was sacrificed for a 2/2 with Wizard Class's level 2, two
//     cards, on the stack (judged-5e4b7440-754-s1).
//
// Priority comes back to the bot once the items resolve (CR 117.3b), in the
// same step, with the same row on offer. A sorcery-speed row is never on
// offer here.
//
// Not held: a row whose cost gives up another permanent, or whose source
// the stack is about to remove, since a response may be its last chance;
// and a row that puts its card on top of the library while an item of the
// bot's draws, because that draw is then the card.
//
// The rule only moves the activation later. It does not say the row is
// worth its cost once the stack is empty; that is the row's price.

// activationWaitsForOwnStack reports whether m waits for the bot's own
// items on the stack to resolve.
func (p *Policy) activationWaitsForOwnStack(st *state, m legal.Move) bool {
	if !p.cfg.ActivationWaitsForOwnStack || m.Kind != legal.KindActivate || !st.myTurn || len(st.view.StackItems) == 0 {
		return false
	}
	adds := false
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			return false
		}
		adds = adds || st.itemAddsManaOrCards(it)
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || row.ManaCost == "" ||
		len(ap.SacrificeIDs) > 0 || len(ap.ExilePermanentIDs) > 0 {
		return false
	}
	if p.dyingAnyway(st, src) > 0 || st.ownStackTargets(src.InstanceID) {
		return false
	}
	if len(ap.Targets) == 0 {
		return adds && row.Purpose != nil && row.Purpose.CreatureTokens > 0
	}
	for _, t := range ap.Targets {
		if c := st.graveyard[t.ID]; c == nil || c.Owner != st.me {
			return false
		}
	}
	return !(adds && strings.Contains(strings.ToLower(row.Label), "on top of your library"))
}

// itemAddsManaOrCards reports whether stack item it adds mana or draws
// cards: its words say so (addsManaOrCards), its spell declares draws, or
// it is a Class's level-up whose level declares them (level_adds).
func (st *state) itemAddsManaOrCards(it *protocol.StackItemView) bool {
	if addsManaOrCards(it) {
		return true
	}
	if c := st.stack[it.SourceCardID]; c != nil && c.Purpose != nil && c.Purpose.Draws > 0 {
		return true
	}
	_, row := st.stackItemRow(it)
	if row == nil {
		return false
	}
	for i := range row.LevelAdds {
		if row.LevelAdds[i].Fires == "becomes_level" && row.LevelAdds[i].Draws > 0 {
			return true
		}
	}
	return false
}
