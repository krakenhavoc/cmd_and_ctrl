package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// activation_pain.go is #9987's first remainder
// (Config.ActivationPainReadsStack): stack_pain.go's CastPainReadsStack
// read only casts, so an activated ability paid through City of Brass at
// 4 life, with Aurelia, the Law Above's 3 damage on the stack, was still
// priced as if the pain were free.
//
// The activation's mana cost (the move's own declared cost, else its row's
// charged cost with X) is paid from the bot's untapped sources painless
// first, as castPainLoss pays a cast's; the source itself is left out when
// its cost taps it. Each painful unit spent is a life, and when that life
// with stackLossAtMe is all the bot's life the activation is refused like
// any other suicide.

// activationPainLoss is the life m's mana costs the bot when m is an
// activation. Zero when the switch is off, when the cost can't be read,
// or when the bot's sources can't pay it.
func (p *Policy) activationPainLoss(st *state, m legal.Move) int {
	if !p.cfg.ActivationPainReadsStack || m.Kind != legal.KindActivate || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil {
		return 0
	}
	row := activatedRow(src, cp.AbilityIndex)
	var cost manaCost
	switch {
	case m.Cost != nil && m.Cost.Mana != "":
		cost = parseManaCost(m.Cost.Mana, 0)
	case row != nil && row.ChargedManaCost != nil:
		cost = parseManaCost(*row.ChargedManaCost, cp.XValue)
	case row != nil:
		cost = parseManaCost(row.ManaCost, cp.XValue)
	default:
		return 0
	}
	if cost.total() == 0 {
		return 0
	}
	skip := ""
	if row != nil && row.TapCost {
		skip = src.InstanceID
	}
	units := st.painUnitsWithout(p.manaModel(st), skip)
	before := painCount(units)
	if before == 0 {
		return 0
	}
	left, ok := payMana(units, cost, nil)
	if !ok {
		return 0
	}
	return before - painCount(left)
}

// chargeActivationPainOnStack refuses m's activation when the life its
// mana costs, with the damage to the bot already on the stack, is all the
// bot's life.
func (p *Policy) chargeActivationPainOnStack(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if v <= suicideValue {
		return v, reason
	}
	n := p.activationPainLoss(st, m)
	if n <= 0 {
		return v, reason
	}
	if n+st.stackLossAtMe() >= st.myEval.Life {
		return suicideValue, "activation declined: the life its mana costs, with the damage on the stack, takes the bot's last life"
	}
	return v, reason
}
