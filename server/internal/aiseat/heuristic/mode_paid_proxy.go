package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_paid_proxy.go is Config.ModeProxyByManaPaid (bot281): a modal
// instant or sorcery whose extra bullets are bought with mana keeps the
// mana-value proxy of what it pays.
//
// An instant or sorcery without a priced purpose is worth SpellPerMana
// for each point of its printed mana value (resolvedValueFor's proxy).
// For a modal card whose bullets declare nothing, that is the same for
// one bullet and for every bullet: Promise of Power entwined (CR 702.42,
// {4} more: draw five and an X/X flying Demon) priced 1.80, as did each
// bullet alone, and the tie cast "draw five" alone with nine Swamps up.
// The same holds for escalate's mana (CR 702.120a) and for Spree's
// bullet costs (CR 702.172a).
//
// With the switch on, a cast of two or more bullets on the proxy also
// gets SpellPerMana for each point it pays over its printed mana value
// (the move's announced mana: the extra bullets' cost). A bullet bought
// with discards or taps adds nothing, as before; one cast of a single
// bullet is unchanged, as is any cast whose bullets the policy prices.
// The bot still pays only when it has the mana, and the plan and
// mana-holding windows still see the whole cost.

// extraModesProxy is the proxy for the mana cp's extra bullets pay; 0
// for any other cast.
func (p *Policy) extraModesProxy(card *protocol.CardView, cp castParams, m legal.Move, ps purposeSet) float64 {
	if !p.cfg.ModeProxyByManaPaid || card == nil || card.Modes == nil || len(cp.Modes) < 2 {
		return 0
	}
	if card.IsCommander || isCreature(card) || isPermanentSpell(card) || p.purposePriced(ps) {
		return 0
	}
	if m.Cost == nil || m.Cost.Mana == "" {
		return 0
	}
	extra := manaValue(m.Cost.Mana, cp.XValue) - manaValue(card.ManaCost, cp.XValue)
	if extra <= 0 {
		return 0
	}
	return p.cfg.SpellPerMana * float64(extra)
}
