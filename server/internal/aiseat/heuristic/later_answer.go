package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// later_answer.go is #6770's Config.LaterActivationsKeepAnswer: in the
// bot's own main phase, an activation it can make later at little or no
// loss leaves a held counterspell's or shield's mana.
//
// holdUp (holdup.go) weighs that phase's line against a held card's mana,
// and the hold has to win by PassThreshold. It charges the line's
// activations their mana (HoldUpChargesRows), but at their whole price, as
// if the activation were lost with the window. A cast that waits a turn is
// a turn of development lost. These two are not:
//
//   - A mana sink that works at instant speed is on offer in the end step
//     before the bot's turn too, where it needs only LeftoverThreshold and
//     nothing is kept for (sinkSpendsReserve already makes it wait on the
//     opponents' turns). At the flat ActivateBase plus PassThreshold it
//     outbid a counterspell's hold at any table, so it was never kept for.
//     A land animated before combat has no such later window, but its price
//     is what this turn's attack is worth (animate_attack.go), so the hold
//     still has to be worth more than that.
//   - An equip after combat. No attack is left for it to help, and the
//     same equip is on offer in the bot's next main phase, before the next
//     attack. What waiting costs is the turn cycle in between, so it is
//     weighed at laterEquipShare of its price. At 5 life
//     judged-53e54737-1781-s0 spent its last untapped land on Swiftfoot
//     Boots for a creature that could not attack, with An Offer You Can't
//     Refuse in hand.
//
// A mana sink has no {T} in its cost (mana_sink.go), so the first rule never
// read Tocasia's Dig Site's "{3}, {T}: Surveil 1." or Castle Vantress's
// scry, and each took a held counterspell's mana at the flat ActivateBase.
// With Config.LaterCardFlowKeepsAnswer an activation that sameInEndStep
// (activation_answer.go) says the end step before the bot's turn makes as
// well is read as a sink is. A source that taps for it untaps once either
// way (CR 502.3), so waiting makes no fewer activations. The mana the
// source would have made itself is charged with the cost.
//
// Config.ActivationsKeepAnswer (activation_answer.go) is the same question on
// the other turns, and for an activation that loses nothing by waiting.
//
// So, with the switch on, such an activation waits while its mana leaves
// a counterspell or a shield uncastable that the bot's mana casts now and
// the hold, its value times its chance, is worth more. An answer the mana
// can't cast, or still casts afterwards, holds nothing up.

// laterEquipShare is the part of an equip's price a turn cycle's wait
// loses. holdRemovalShare is the same reading of held removal: the card is
// not lost, only the turn.
const laterEquipShare = holdRemovalShare

// laterHolds are the counterspells and shields worth keeping mana for,
// and nil when no activation is weighed against them in this window. Like
// sinkSpendsReserve, it needs HoldUpChargesRows, which charges a row's mana.
func (p *Policy) laterHolds(st *state, moves []legal.Move) []holdCard {
	if !p.cfg.LaterActivationsKeepAnswer || !p.cfg.HoldUpMana || !p.cfg.HoldUpChargesRows || !st.sorcerySpeed || indexOfKind(moves, legal.KindActivate) < 0 {
		return nil
	}
	var out []holdCard
	// Only a sure hold reads the moves' prices, and those are left out.
	for _, h := range p.holdCards(st, moves, make([]float64, len(moves))) {
		if h.kind == holdCounter || h.kind == holdShield {
			out = append(out, h)
		}
	}
	return out
}

// laterKeepsAnswer is the one of holds that activation m, priced v, waits
// for, or nil.
func (p *Policy) laterKeepsAnswer(st *state, m legal.Move, v float64, holds []holdCard) *holdCard {
	if len(holds) == 0 || m.Kind != legal.KindActivate {
		return nil
	}
	ap := decode[activateParams](m.Params)
	row := rowAt(st.bf[ap.SourceCardID], ap.AbilityIndex)
	switch {
	case row == nil:
		return nil
	case row.Equip:
		if st.step != "postcombat_main" {
			return nil
		}
		v *= laterEquipShare
	case p.cfg.LaterCardFlowKeepsAnswer && p.sameInEndStep(st, m, v):
	case row.SorcerySpeed || !p.manaSink(st, m) || p.oneShotCounters(st, m) || p.classLevelOneShot(st, m) || p.hostExileOneShot(st, m):
		return nil
	}
	cost, ok := p.sinkCost(st, m)
	if !ok || cost.total() == 0 {
		return nil
	}
	base, rest := p.manaBeside(st, ap)
	var best *holdCard
	for i := range holds {
		h := &holds[i]
		if w := h.chance * h.value; w > v && (best == nil || w > best.chance*best.value) && spendLeavesHeld(base, rest, cost, h.cost) {
			best = h
		}
	}
	return best
}
