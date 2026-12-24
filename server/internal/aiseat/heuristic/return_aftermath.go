package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// return_aftermath.go is what a graveyard return does besides the card it
// brings back (#6699): three switches, each on in DefaultConfig.
//
//   - Config.DrainGainsLife: a devotion drain gives its controller the life
//     the opponents lose. xDrainCastValue counted only their loss, so at 3
//     life Gray Merchant's drain for 3 was worth 0.90 and Titania's 5/3
//     body came back instead (judged-f249941e-1682-s3).
//   - Config.PriceReturnLifeLoss: a trigger that returns a card and then
//     takes its mana value in life (Phyrexian Delver) is charged that life
//     per pick, as Reanimate's cast is (resolution_life.go), and a pick
//     that would take the bot below LifeFloor is refused.
//   - Config.KeepReanimationTarget: a creature card returned to hand is one
//     fewer for the reanimation spell the bot already holds. With Zombify in
//     hand, taking Titania back and leaving Sheoldred is the better use of
//     both (judged-fa1470af-983-s1).

// drainGainValue is the life the bot gains from a devotion drain of x:
// what each opponent that can lose life loses, priced over the bot's own
// life curve.
func (p *Policy) drainGainValue(st *state, x int) float64 {
	if !p.cfg.DrainGainsLife || st.myEval == nil || x <= 0 {
		return 0
	}
	gain := 0
	for _, o := range st.opps {
		if !o.Eliminated && !o.CantLoseLife {
			gain += x
		}
	}
	return st.w.LifeCostValue(st.myEval.Life+gain, gain)
}

// returnLifeLoss is what a trigger row that declares
// LosesLifeTargetManaValue takes from the bot for these graveyard picks,
// at LifeCostValue; suicideValue's size when it would leave the bot below
// LifeFloor.
func (p *Policy) returnLifeLoss(st *state, pu *protocol.PurposeView, targets []targetRef) float64 {
	if !p.cfg.PriceReturnLifeLoss || pu == nil || !pu.LosesLifeTargetManaValue {
		return 0
	}
	loss := 0
	for _, t := range targets {
		if c := st.graveyard[t.ID]; c != nil {
			loss += manaValue(c.ManaCost, 0)
		}
	}
	if loss == 0 {
		return 0
	}
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return -suicideValue
	}
	return st.w.LifeCostValue(life, loss)
}

// reanimationTargetLoss is what taking graveyard card c to hand costs the
// reanimation spells the bot holds and can pay for after its next land:
// the best target of each now, less its best target without c. The most
// any one spell loses, since they would not all want the same card.
func (p *Policy) reanimationTargetLoss(st *state, c *protocol.CardView) float64 {
	if !p.cfg.KeepReanimationTarget || !isCreature(c) {
		return 0
	}
	worst := 0.0
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		e := entryAt(h.Purpose, 0)
		if e == nil || !e.Reanimates || h.LegalTargets == nil || manaValue(h.ManaCost, 0) > st.manaSources()+1 {
			continue
		}
		with, without, legal := 0.0, 0.0, false
		for _, id := range h.LegalTargets.Cards {
			g := st.graveyard[id]
			if g == nil {
				continue
			}
			v := p.returnedPermanentValue(st, g)
			with = max(with, v)
			if id == c.InstanceID {
				legal = true
			} else {
				without = max(without, v)
			}
		}
		if legal {
			worst = max(worst, with-without)
		}
	}
	return worst
}
