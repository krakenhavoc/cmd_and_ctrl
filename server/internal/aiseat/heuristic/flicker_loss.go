package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// flicker_loss.go is Config.OwnFlickerChargesLoss (#8223, bot122): what a
// declared flicker of the bot's own nontoken permanent does not bring back.
//
// The permanent returns as a new object (CR 400.7). Its counters stay
// behind (CR 122.2), and an Aura that was on it is put into its owner's
// graveyard (CR 704.5m). ownFlickerValue (flicker_picks.go) prices the save
// and the repeated enters trigger with the permanent as it stands, so
// without this charge a creature that is mostly counters was saved, or
// flickered for nothing, at its full size.
//
// The charge comes off the whole of the gain, a save's included: a save is
// the chance of losing the permanent times its value, and the counters are
// gone whether the flicker or the removal takes them, so what the flicker
// is worth is that chance times the value less what it gives up itself.
// The Equipment it drops is own_flicker_equipment.go's (#8372) and is not
// charged again here.
//
// A planeswalker enters with its printed loyalty (CR 306.5b), so a flicker
// costs it the loyalty above that and gives back the loyalty below it
// (Config.OwnFlickerResetsLoyalty).

// flickerObjectLoss is what the bot's own permanent c loses for good in a
// flicker; zero with both switches off. It is negative for a creature that
// sheds more -1/-1 counters than it loses +1/+1 counters.
func (p *Policy) flickerObjectLoss(st *state, c *protocol.CardView) float64 {
	if c == nil || c.Controller != st.me {
		return 0
	}
	v := p.flickerLoyaltyLoss(st, c)
	if !p.cfg.OwnFlickerChargesLoss {
		return v
	}
	plus, minus := c.Counters["+1/+1"], c.Counters["-1/-1"]
	// The toughness it comes back with: marked damage is gone too, and so
	// is what an attachment that falls off was granting.
	toughness := c.Toughness - plus + minus
	for _, a := range st.attachedTo(c) {
		if g, ok := readAttachRows(a); ok {
			toughness -= g.pump.Toughness
		}
		if a.Controller == st.me && isType(a, "aura") {
			// As the card it is, not the small premium of an Aura whose
			// host already shows the bonus (Weights.AttachedAura).
			v += st.w.permanentValue(a)
		}
	}
	if !isCreature(c) {
		return v
	}
	if plus > 0 && toughness <= 0 {
		return v + st.permanentValue(c)
	}
	return v + (st.w.Power+st.w.Toughness)*float64(plus-minus)
}

// flickerLoyaltyLoss is the loyalty the bot's planeswalker c loses in a
// flicker, negative when it comes back with more; zero with the switch off
// and for a card that enters with no printed loyalty.
func (p *Policy) flickerLoyaltyLoss(st *state, c *protocol.CardView) float64 {
	if !p.cfg.OwnFlickerResetsLoyalty || c.StartingLoyalty <= 0 || !isType(c, "planeswalker") {
		return 0
	}
	return -st.w.loyaltyChange(c, c.StartingLoyalty-c.Counters["loyalty"])
}

// attachedTo is every permanent attached to c, in the battlefield's order,
// so a sum over it is the same on every replay.
func (st *state) attachedTo(c *protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.AttachedTo != nil && a.AttachedTo.Kind == "card" && a.AttachedTo.ID == c.InstanceID {
			out = append(out, a)
		}
	}
	return out
}
