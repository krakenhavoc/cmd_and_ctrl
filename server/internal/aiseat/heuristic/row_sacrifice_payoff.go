package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// row_sacrifice_payoff.go is Config.PriceRowSacrificePayoffs (#7081): an
// activated row of the bot's own that asks "you may sacrifice a
// creature. When you do, …" as it resolves, and declares what that buys
// (Purpose.SacrificePayoff, as #6984's triggered rows do): Grist, the
// Hunger Tide's −2, "destroy target creature or planeswalker".
//
// Before, the row declared nothing, so it kept the flat ActivateBase less
// two loyalty (−0.30) and was taken in 0 of 251 windows in #3615's
// precons4 sweep. And had it been taken, its prompt would have been
// declined: sacrifice_payoff.go read only triggered rows, so every
// answer scored "unrecognised choice" and "choose nothing" won.
//
// With the switch on, the activation is priced at the best creature to
// give up: the payoff with that creature gone less its sacrifice cost
// (sacrificePayoffGain, sacrificePayoffCost), never below nothing, since
// the sacrifice is a "may". With no creature to give up, or nothing the
// payoff reaches, it is worth nothing and its own cost keeps it below
// passing. The prompt the row asks as it resolves is answered the same
// way (sacrificePayoffValue).

// rowSacrificePayoff is the SacrificePayoff an activated row declares,
// nil when it declares none.
func rowSacrificePayoff(row *protocol.ActivatedAbilityView) *protocol.SacrificePayoffView {
	if row == nil || row.Purpose == nil {
		return nil
	}
	return row.Purpose.SacrificePayoff
}

// rowSacrificePayoffValue prices row when it declares a sacrifice payoff,
// false otherwise or with the switch off.
func (p *Policy) rowSacrificePayoffValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	sp := rowSacrificePayoff(row)
	if !p.cfg.PriceRowSacrificePayoffs || sp == nil || src == nil || src.Controller != st.me || st.bf[src.InstanceID] == nil {
		return 0, false
	}
	return p.bestSacrificePayoff(st, sp, src), true
}

// bestSacrificePayoff is sp at the bot's best creature to give up, never
// below nothing: the sacrifice is a "may".
func (p *Policy) bestSacrificePayoff(st *state, sp *protocol.SacrificePayoffView, src *protocol.CardView) float64 {
	best := 0.0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) || c.InstanceID == src.InstanceID {
			continue
		}
		named := []string{c.InstanceID}
		if v := p.sacrificePayoffGain(st, sp, src, c) - p.sacrificePayoffCost(st, c, named); v > best {
			best = v
		}
	}
	return best
}

// activatedSacrificePayoff is the SacrificePayoff an activated row of the
// prompt's source declares, for a prompt such a row asks, with the
// switch on; nil otherwise.
func (p *Policy) activatedSacrificePayoff(st *state, ch *protocol.PendingChoiceView) (*protocol.SacrificePayoffView, *protocol.CardView) {
	if !p.cfg.PriceRowSacrificePayoffs || ch == nil || ch.ChooseMin != 0 || ch.ChooseMax != 1 {
		return nil, nil
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return nil, nil
	}
	for i := range src.ActivatedAbilities {
		if sp := rowSacrificePayoff(&src.ActivatedAbilities[i]); sp != nil {
			return sp, src
		}
	}
	return nil, nil
}

// bestDestroyCreatureOrPlaneswalker is the best opposing creature or
// planeswalker to destroy, `gone` left out. Never below zero: the
// target is chosen afterwards.
func (p *Policy) bestDestroyCreatureOrPlaneswalker(st *state, src, gone *protocol.CardView) float64 {
	best := 0.0
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.InstanceID == gone.InstanceID || hasKeyword(c, "indestructible") || p.payoffCantTarget(c, src) ||
			!(isCreature(c) || isType(c, "planeswalker")) {
			continue
		}
		if v := st.cardTargetValue(p.cfg, c.InstanceID); v > best {
			best = v
		}
	}
	return best
}
