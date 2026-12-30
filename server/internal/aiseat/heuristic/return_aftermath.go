package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_aftermath.go is what a graveyard return does besides the card it
// brings back (#6699): five switches, each on in DefaultConfig.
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
//   - Config.LeaveForRecursion: a creature card Meren can put onto the
//     battlefield at the end step is not lost by leaving it. Ripples of
//     Undeath took Carrion Feeder to hand and left Deadly Dispute, which
//     nothing gets back (judged-366dcf34-2376-s0).
//   - Config.ReturnBounceLand: a bounce land that comes back beside a
//     tapped land costs no mana this turn, taps for two from the next and
//     puts a land in hand to play. Titania took a Swamp instead
//     (judged-709dc879-1834-s0).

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
	worst := p.boardReanimationTargetLoss(st, c)
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		e := entryAt(h.Purpose, 0)
		if e == nil || !e.Reanimates || h.LegalTargets == nil || manaValue(h.ManaCost, 0) > st.manaSources()+1 {
			continue
		}
		if e.ReturnTerms != nil {
			// #8543 (conditional_returns.go).
			worst = max(worst, p.returnTermsTargetLoss(st, h, c))
			continue
		}
		worst = max(worst, p.targetLoss(st, h.LegalTargets, c))
	}
	return worst
}

// targetLoss is what a reanimation with the legal targets lt loses without
// graveyard card c: its best target now, less its best target then. Zero
// when c is no target of it.
func (p *Policy) targetLoss(st *state, lt *protocol.LegalTargetsView, c *protocol.CardView) float64 {
	with, without, legal := 0.0, 0.0, false
	for _, id := range lt.Cards {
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
	if !legal {
		return 0
	}
	return with - without
}

// recursionLeavesValue is what taking the picked graveyard cards costs the
// bot's own recursion: a permanent of the bot's that returns a creature
// card to the battlefield within its experience counters each turn
// (returns_within_experience: Meren). She takes one card a turn, so the
// creatures in her reach come back best first, each a turn later than the
// last (handTurnDiscount), for no mana. The cost is what that line is worth
// less without the picks: little when a better creature stays behind.
func (p *Policy) recursionLeavesValue(st *state, ids []string) float64 {
	if !p.cfg.LeaveForRecursion || st.seat == nil || !st.returnsWithinExperience() {
		return 0
	}
	var with, without []float64
	yard := st.seat.Graveyard.Cards
	for i := range yard {
		c := &yard[i]
		if !isCreature(c) || manaValue(c.ManaCost, 0) > st.seat.Counters["experience"] {
			continue
		}
		v := st.cardValue(p.cfg, c)
		with = append(with, v)
		if !slices.Contains(ids, c.InstanceID) {
			without = append(without, v)
		}
	}
	return max(returnsInTurn(with)-returnsInTurn(without), 0)
}

// returnsInTurn is the worth of getting vals back one a turn from the next
// turn on, the best first.
func returnsInTurn(vals []float64) float64 {
	slices.Sort(vals)
	total := 0.0
	for _, v := range vals {
		total = handTurnDiscount * (max(v, 0) + total)
	}
	return total
}

// returnsWithinExperience reports whether a permanent of the bot's has a
// triggered row that declares returns_within_experience.
func (st *state) returnsWithinExperience() bool {
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Targets == nil {
				continue
			}
			for j := range *r.Purpose.Targets {
				if (*r.Purpose.Targets)[j].ReturnsWithinExperience {
					return true
				}
			}
		}
	}
	return false
}

// returnedBounceLand is what bounce land c (returns_land_on_entry) adds
// over another land when it comes back beside a tapped land of the bot's,
// which it returns: a land card in hand, worth what cardValue says of
// one. Zero when no land is tapped, since it would then return one with
// its mana unspent, or when one more untapped land would pay for a card
// in hand the open mana cannot.
func (p *Policy) returnedBounceLand(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReturnBounceLand || c.Purpose == nil || !c.Purpose.ReturnsLandOnEntry {
		return 0
	}
	tapped := false
	for _, b := range st.bfCards() {
		tapped = tapped || (b.Controller == st.me && isLand(b) && b.Tapped)
	}
	if !tapped {
		return 0
	}
	open := st.openManaOf(st.me)
	hand := st.seatHand()
	for i := range hand {
		if !isLand(&hand[i]) && manaValue(hand[i].ManaCost, 0) == open+1 {
			return 0
		}
	}
	return st.cardValue(p.cfg, c)
}
