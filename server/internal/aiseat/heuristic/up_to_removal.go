package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// up_to_removal.go is #7631's Config.UpToRemovalNeedsPick: a removal spell
// whose targets are all "up to", cast at nothing.
//
// Unexplained Absence exiles "up to one target nonland permanent" of each
// player, so a cast that names none is legal and does nothing. Its row
// declares only that it removes, so the cast kept the mana-value price of
// "what the spell does" (+1.20). It has no pick to hold, and in seed
// 11500001 every other cast on offer named a permanent of the bot's own, so
// the bot spent four mana and the card on nothing.
//
// Such a cast now drops that price and is worth less than the card.

// removesNothing reports whether a cast of card names no target for a
// spell that only removes what it targets.
func (p *Policy) removesNothing(card *protocol.CardView, cp castParams, targets []targetRef) bool {
	if !p.cfg.UpToRemovalNeedsPick || card == nil || len(targets) > 0 || card.Modes != nil || isPermanentSpell(card) {
		return false
	}
	pv := castStatementPurpose(card, cp, targetRef{})
	return removesOwn(pv) && !pv.Priced() && onlyUpToTargets(card)
}

// onlyUpToTargets reports whether card has a target clause and may name no
// target for any of them.
func onlyUpToTargets(card *protocol.CardView) bool {
	if len(card.Clauses) > 0 {
		for i := range card.Clauses {
			if card.Clauses[i].Min > 0 {
				return false
			}
		}
		return true
	}
	return card.LegalTargets != nil && card.LegalTargets.Min == 0
}
