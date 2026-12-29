package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_answer.go is #6770's Config.ActivationsKeepAnswer: an
// activated ability is charged for the held counterspell or shield its
// mana would leave uncastable until the bot untaps.
//
// Three rules covered parts of this. holdUp (holdup.go) weighs the bot's
// own main phase. On the other turns sinkSpendsReserve (held_spend.go)
// keeps a counterspell's or a shield's mana, but only from a mana sink,
// the move taken when nothing else clears its bar; and takeSpendsHeld
// keeps it from any move, but only for held removal. So an activation
// that clears InstantThreshold on its own was never asked about a
// counterspell. In judged42's `judged-187c1d3e-1088-s1` the bot paid for
// Phyrexian Reclamation ({1}{B}, 2 life: a creature card back to hand)
// twice in an opponent's main phase, and Counterpoint and Confirm
// Suspicions were dead for the next opponent's turn.
//
// With the switch on, an activation whose mana leaves a counterspell or
// shield uncastable that the mana casts now waits in two cases. The hold
// is worth what holdUp already says, its value times its chance.
//
//   - The hold is worth more than the activation. The bot's own main
//     phase is left to holdUp, and a mana sink to sinkSpendsReserve.
//   - The activation is worth the same in the end step before the bot's
//     turn, whatever its price: it only scries, surveils or draws, or it
//     returns a card from the bot's own graveyard to its hand, and it
//     costs only mana, taps and life. Mana does not come back before the
//     bot's untap step (CR 502.3), so waiting costs the bot nothing: the
//     end step pays for the activation if no answer was needed. In the
//     bot's own main phase the card could be used this turn, so there it
//     waits only when the activation spends the last of the mana and no
//     land drop is left.
//
// Nothing waits in the end step before the bot's turn, where the mana is
// free to spend, and nothing waits for an answer that stays payable.

// reactiveHolds are the counterspells and shields in hand worth keeping
// mana open for, and nil when no activation is charged for them in this
// window. A forced attack's mana (holdForced) is not an answer: the
// attack is worth forcing on its own turn or not at all, and no
// activation waits for it.
func (p *Policy) reactiveHolds(st *state, moves []legal.Move) []holdCard {
	if !p.cfg.ActivationsKeepAnswer || !p.cfg.HoldUpMana || st.beforeMyUntap {
		return nil
	}
	any := false
	for i := range moves {
		any = any || moves[i].Kind == legal.KindActivate
	}
	if !any {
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

// activationWaits reports whether activation moves[i], priced v, waits
// for one of holds. free says that waiting costs nothing: the end step
// before the bot's turn makes the same activation.
func (p *Policy) activationWaits(st *state, moves []legal.Move, i int, v float64, holds []holdCard) (waits, free bool) {
	if len(holds) == 0 || moves[i].Kind != legal.KindActivate {
		return false, false
	}
	worth, left := p.strandedHold(st, moves[i], holds)
	if worth <= 0 {
		return false, false
	}
	free = worth > p.cfg.PassThreshold && p.sameInEndStep(st, moves[i], v)
	if st.sorcerySpeed {
		// holdUp weighs the rest of the bot's main phase.
		free = free && left == 0 && indexOfKind(moves, legal.KindLand) < 0 && !st.landDropFindable(moves)
		return free, free
	}
	if p.manaSink(st, moves[i]) && !p.oneShotCounters(st, moves[i]) && !p.classLevelOneShot(st, moves[i]) && !p.hostExileOneShot(st, moves[i]) {
		// sinkSpendsReserve weighs a sink, once nothing else is taken.
		return free, free
	}
	return free || worth > v, free
}

// strandedHold is the largest hold in holds that the bot's mana casts now
// and the mana left after paying activation m does not, and how much mana
// is left. An activation that taps its own source spends that source's
// mana as well.
func (p *Policy) strandedHold(st *state, m legal.Move, holds []holdCard) (worth float64, mana int) {
	ap := decode[activateParams](m.Params)
	cost, ok := p.sinkCost(st, m)
	if !ok {
		return 0, 0
	}
	// #6770 (holdup_tapped_sources.go): a cost that taps a mana source
	// spends its mana with no mana in the cost.
	var taps map[string]bool
	if p.cfg.HoldUpChargesTappedSources {
		taps = p.activationTappedSources(st, ap)
	}
	if cost.total() == 0 && len(taps) == 0 {
		return 0, 0
	}
	base, rest := p.manaBeside(st, ap)
	if len(taps) > 0 {
		rest = p.manaWithout(st, taps)
	}
	for _, h := range holds {
		if !canPay(base, h.cost) {
			continue
		}
		// The payment keeps the held card's colours where it can.
		left, ok := payMana(append([]manaUnit(nil), rest...), cost, h.cost.colored)
		if !ok {
			continue
		}
		if w := h.chance * h.value; w > worth && !canPay(left, h.cost) {
			worth, mana = w, len(left)
		}
	}
	return worth, mana
}

// manaBeside is the bot's mana, and what of it can pay for activation ap:
// a row that taps its own source does not have that source's mana.
func (p *Policy) manaBeside(st *state, ap activateParams) (base, rest []manaUnit) {
	mm := p.manaModel(st)
	base = st.manaAvailable(mm)
	if row := rowAt(st.bf[ap.SourceCardID], ap.AbilityIndex); row != nil && row.TapCost {
		mm.skip = map[string]bool{ap.SourceCardID: true}
		return base, st.manaAvailable(mm)
	}
	return base, base
}

// sameInEndStep reports whether activation m, priced v, does the same in the end
// step before the bot's turn: an instant-speed row that costs only mana,
// taps and life, and that only scries, surveils or draws or returns a
// card from the bot's graveyard to its hand. Nothing an opponent has on
// the stack may target its source or its pick, which could then be gone.
func (p *Policy) sameInEndStep(st *state, m legal.Move, v float64) bool {
	ap := decode[activateParams](m.Params)
	row := rowAt(st.bf[ap.SourceCardID], ap.AbilityIndex)
	if row == nil || row.SorcerySpeed || st.opponentTargetsOnStack(ap.SourceCardID) {
		return false
	}
	if !p.costsOnlyManaAndTaps(st, m) && (v <= p.cfg.InstantThreshold || !costsManaTapsAndLife(m, row)) {
		// The end step takes a row that costs life only above its bar
		// (leftoverEligible): any other would wait for good.
		return false
	}
	if len(ap.Targets) == 0 {
		return cardFlowEffect(row)
	}
	if !returnsOwnCard(row) {
		return false
	}
	for _, t := range ap.Targets {
		c := st.graveyard[t.ID]
		if t.Kind != "card" || c == nil || c.Owner != st.me || st.opponentTargetsOnStack(t.ID) {
			return false
		}
	}
	return true
}

// costsManaTapsAndLife is rowCostsOnlyManaAndTaps for a row of the bot's
// that may also cost life.
func costsManaTapsAndLife(m legal.Move, row *protocol.ActivatedAbilityView) bool {
	if c := m.Cost; c != nil && (c.Loyalty != 0 || len(c.Counters) > 0 || c.Hand > 0 || c.Energy > 0 || c.Mill > 0 || c.LibraryExile > 0 || c.Poison > 0) {
		return false
	}
	r := *row
	r.LifeCost = 0
	return !paramsSet(m.Params, nonManaActivateKeys) && rowCostsOnlyManaAndTaps(&r)
}

// returnsOwnCard reports whether row's whole effect is returning target
// cards from its controller's graveyard to their hand.
func returnsOwnCard(row *protocol.ActivatedAbilityView) bool {
	_, effect, ok := strings.Cut(strings.ToLower(row.Label), ": ")
	effect = strings.TrimSuffix(strings.TrimSpace(effect), ".")
	return ok && strings.HasPrefix(effect, "return ") && !strings.Contains(effect, ". ") &&
		strings.HasSuffix(effect, "from your graveyard to your hand")
}

// takeSpendsWaiting reports whether moves[take], priced takeVal, spends
// the mana of activation moves[waiting], priced waitVal, which waits for
// the end step and is worth more. The take was second to it before the
// activation waited, and still is.
func (p *Policy) takeSpendsWaiting(st *state, moves []legal.Move, take int, takeVal float64, waiting int, waitVal float64) bool {
	if take < 0 || waiting < 0 || takeVal >= waitVal {
		return false
	}
	cost, ok := p.moveCost(st, moves[take])
	if !ok || cost.total() == 0 {
		return false
	}
	act, ok := p.sinkCost(st, moves[waiting])
	return ok && costLeavesHeld(st.manaAvailable(p.manaModel(st)), cost, act)
}
