package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_aura_undo.go is #9690's second half (Config.TeamAuraUndone): a bounce
// is not cast at an opposing permanent that a hostile Aura spell of the
// bot's side on the stack is about to enchant.
//
// At a Two-Headed Giant table (judged120, seed 12012206, turn 11) a head cast
// Darksteel Mutation at the opposing Oblivion Sower, and its teammate then
// cast Ephara's Dispersal at the Sower, priced as removal (+9.89). The
// Dispersal resolves first and returns the Sower to its owner's hand; the
// Mutation then has no legal target and doesn't resolve (CR 608.2b), and the
// opponent recasts the Sower for its enters trigger. The bot spent its card
// to undo its teammate's.
//
// An Aura spell that declares no purpose is read as hostile on an
// opponent's permanent, as aura_host.go reads one, and only a declared buff
// (Purpose.Aura "benefit") is not. The bounce's pick is then worth nothing,
// as a second removal's pick of one permanent is (wasted_targets.go); what
// else the spell does (the Dispersal's surveil) keeps its price.

// teamAuraAt reports whether a hostile Aura spell of the bot's or a
// teammate's on the stack targets opposing permanent id.
func (st *state) teamAuraAt(cfg Config, id string) bool {
	c := st.bf[id]
	if !cfg.TeamAuraUndone || c == nil || c.Controller == st.me || st.mate(c.Controller) {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || it.Controller != st.me && !st.mate(it.Controller) {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil || !isType(card, "aura") || auraPurposeOf(card) == auraBenefit {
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

// castBounces reports whether the cast of card its pick t names returns the
// pick to its owner's hand: the card's own purpose or the chosen mode's
// declares RemovesByBounce.
func (p *Policy) castBounces(card *protocol.CardView, cp castParams, t targetRef) bool {
	if card == nil {
		return false
	}
	if card.Purpose != nil && card.Purpose.RemovesByBounce {
		return true
	}
	if card.Modes == nil || len(cp.Modes) == 0 {
		return false
	}
	pv := castStatementPurpose(card, cp, t)
	return pv != nil && pv.RemovesByBounce
}
