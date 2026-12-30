package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// payment_target.go is #3615 judged26's Config.PaymentKeepsTarget.
//
// The auto-tapper pays a move's mana from whatever the bot has untapped,
// a self-sacrificing mana source (an Eldrazi Spawn's "Sacrifice this
// token: Add {C}", a Treasure) included. When that source is also the
// move's target and nothing else can pay, the payment sacrifices the
// target before the move resolves, and the move is countered for want of
// a legal target: the mana and the source are both gone for nothing.
// judged-b1a7f030-1590-s2: every land tapped, one summoning-sick Eldrazi
// Spawn, and the bot equipped Skullclamp ({1}) to the Spawn. It paid by
// sacrificing the Spawn, and the equip fizzled; next turn the same clamp
// on the same Spawn draws two.
//
// With the switch on, a cast or activation whose every target is the
// bot's own permanent that makes mana only by sacrificing itself, and
// whose mana is more than the rest of the bot's untapped sources and its
// pool make (the source an activation taps left out), is priced at
// emptyActivation, below the pass.

// paymentTakesTargets reports whether paying m must sacrifice every one
// of its targets.
func (p *Policy) paymentTakesTargets(st *state, m legal.Move) bool {
	if !p.cfg.PaymentKeepsTarget || st.seat == nil {
		return false
	}
	var targets []targetRef
	tapped := ""
	switch m.Kind {
	case legal.KindCast:
		targets = decode[castParams](m.Params).Targets
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		targets = cp.Targets
		if src := st.bf[cp.SourceCardID]; src != nil {
			if row := activatedRow(src, cp.AbilityIndex); row != nil && row.TapCost {
				tapped = cp.SourceCardID
			}
		}
	default:
		return false
	}
	if len(targets) == 0 {
		return false
	}
	need := st.manaSpentBy(m)
	if need <= 0 {
		return false
	}
	inTargets := map[string]bool{}
	for _, t := range targets {
		c := st.bf[t.ID]
		if c == nil || !paysOnlyBySacrifice(st, c) {
			return false
		}
		inTargets[t.ID] = true
	}
	have := protocol.ManaPoolTotal(st.seat.ManaPool)
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped || c.InstanceID == tapped || inTargets[c.InstanceID] {
			continue
		}
		if r := repeatableMana(c); r > 0 {
			have += r
		} else if sacrificesForMana(c) {
			have++
		}
	}
	return need-have >= len(inTargets)
}

// paysOnlyBySacrifice reports whether c is the bot's own untapped
// permanent whose only mana comes from sacrificing it.
func paysOnlyBySacrifice(st *state, c *protocol.CardView) bool {
	return c.Controller == st.me && !c.Tapped && repeatableMana(c) <= 0 && sacrificesForMana(c)
}

// paymentBodyCost is what the creatures m's payment must sacrifice are
// worth on the battlefield: the mana beyond the bot's pool, its untapped
// repeatable sources (the source an activation taps left out) and its
// noncreature self-sacrificing ones (a Treasure) is paid by creatures
// that make mana by sacrificing themselves (an Eldrazi Spawn), the
// cheapest first, and each is charged crackedBodyLoss. Off, or when the
// payment cracks no creature, it is 0.
func (p *Policy) paymentBodyCost(st *state, m legal.Move) float64 {
	if !p.cfg.PaymentKeepsTarget || st.seat == nil {
		return 0
	}
	tapped := ""
	switch m.Kind {
	case legal.KindCast:
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil {
			if row := activatedRow(src, cp.AbilityIndex); row != nil && row.TapCost {
				tapped = cp.SourceCardID
			}
		}
	default:
		return 0
	}
	need := st.manaSpentBy(m)
	if need <= 0 {
		return 0
	}
	have := protocol.ManaPoolTotal(st.seat.ManaPool)
	var bodies []float64
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped || c.InstanceID == tapped {
			continue
		}
		switch {
		case repeatableMana(c) > 0:
			have += repeatableMana(c)
		case !sacrificesForMana(c):
		case isCreature(c):
			bodies = append(bodies, p.crackedBodyLoss(st, c))
		default:
			have++
		}
	}
	short := need - have
	if short <= 0 || len(bodies) == 0 {
		return 0
	}
	slices.Sort(bodies)
	cost := 0.0
	for i := 0; i < short && i < len(bodies); i++ {
		cost += bodies[i]
	}
	return cost
}

// crackedBodyLoss is what cracking c, a creature that makes mana by
// sacrificing itself, loses: its sacrificeLoss, or, when an Equipment of
// the bot's that kills its host for cards (Skullclamp, clampRows) would
// kill c, those cards, whichever is more.
func (p *Policy) crackedBodyLoss(st *state, c *protocol.CardView) float64 {
	loss := st.sacrificeLoss(p.cfg, c)
	for _, e := range st.bfCards() {
		if e.Controller != st.me {
			continue
		}
		drop, draws, ok := clampRows(e)
		if ok && c.Toughness-c.DamageMarked <= drop {
			loss = max(loss, p.drawsValue(st, float64(draws), nil))
		}
	}
	return loss
}
