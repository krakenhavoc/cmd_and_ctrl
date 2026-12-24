package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_charge.go is #7627's Config.ChargeWardCost: a ward the bot pays in
// life, a discard or a sacrifice is charged to the target that has it.
//
// PriceUnpaidWard and CastReadsWard (#6896, #7275) drop a target whose
// ward the bot cannot pay and read a payable one as free. For mana that is
// close enough, the mana being spare or the target dropped. For any other
// cost it is not: Constable Odo's stun went to Vein Ripper ("ward,
// sacrifice a creature") at the price of the 6/5 alone, and the bot gave up
// a creature for it (judged-76e76d36-1566-s3).
//
//   - "Pay N life": the life, on the life curve;
//   - "Discard a card": the hand card the bot would keep least;
//   - "Sacrifice a creature": the bot's cheapest one, and with none the
//     target is worth nothing.
//
// The cost is read by the readers ward_targets.go and low_life_picks.go
// already have; a ward they do not know is free, as before.
//
// A trigger's controller may let the ward counter it, so a trigger's pick
// never falls below nothing for its ward. A cast or an activation has
// spent its card or its cost by then and pays the whole charge.

// wardCharge is what paying c's ward costs the bot beyond mana. spent is
// the hand card the move itself uses. payable is false when the ward asks
// for a creature the bot does not have.
func (p *Policy) wardCharge(st *state, c *protocol.CardView, spent string) (cost float64, payable bool) {
	if c == nil || c.Controller == st.me || st.seat == nil {
		return 0, true
	}
	if wardSacrificesCreature(c) {
		best, any := 0.0, false
		for _, own := range st.bf {
			if own.Controller != st.me || !isCreature(own) {
				continue
			}
			if v := st.sacrificeLoss(p.cfg, own); !any || v < best {
				best, any = v, true
			}
		}
		return max(best, 0), any
	}
	text, _ := wardCost(c)
	if m := wardLifeRe.FindStringSubmatch(text); m != nil {
		n := bulletCount(m[1])
		if n >= st.myLife() {
			// Not payable: ward_targets.go and ward_cast.go read that.
			return 0, true
		}
		return st.w.LifeCostValue(st.myLife(), n), true
	}
	if !strings.Contains(text, "discard") {
		return 0, true
	}
	best, any := 0.0, false
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if h.InstanceID == spent {
			continue
		}
		if v := st.handKeepValue(p.cfg, h); !any || v < best {
			best, any = v, true
		}
	}
	return max(best, 0), true
}

// wardChargedPick charges a trigger's picks for their wards.
func (p *Policy) wardChargedPick(st *state, picks []*protocol.CardView, v float64, why string) (float64, string) {
	if !p.cfg.ChargeWardCost || v <= 0 {
		return v, why
	}
	cost := 0.0
	for _, c := range picks {
		n, payable := p.wardCharge(st, c, "")
		if !payable {
			return 0, "pick target: nothing to pay its ward with"
		}
		cost += n
	}
	if cost <= 0 {
		return v, why
	}
	return max(v-cost, 0), why + " (less its ward)"
}

// moveWardCharge is what a cast's or an activation's targets charge it for
// their wards.
func (p *Policy) moveWardCharge(st *state, m legal.Move) float64 {
	if !p.cfg.ChargeWardCost || st.view == nil {
		return 0
	}
	var targets []targetRef
	spent := ""
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil {
			return 0
		}
		targets, spent = spellTargets(card, cp), cp.InstanceID
	case legal.KindActivate:
		targets = decode[activateParams](m.Params).Targets
	default:
		return 0
	}
	cost := 0.0
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		n, _ := p.wardCharge(st, st.bf[t.ID], spent)
		cost += n
	}
	return cost
}
