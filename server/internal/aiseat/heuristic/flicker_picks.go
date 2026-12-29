package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flicker_picks.go is #7086's Config.PriceFlickers: a pick a clause exiles
// and returns to the battlefield (TargetPurpose.Flickers, Eldrazi
// Confluence's second mode) is removal only on a token.
//
// The flicker declared nothing, so cardTargetValue priced an opposing
// pick as removed for good. A permanent that is not a token comes back
// at once as a new object (CR 400.7), untouched in what it is worth to
// its controller; a token can't come back (CR 111.7), and is gone. On
// precon 54505 A T5 the flicker of a 7/8 Benthic Anomaly and of an Omo
// token were each a removal's price, beside three +3/-3s on the Anomaly
// that actually kill it.
//
// With the switch an opposing token keeps the removal price and any
// other opposing pick is worth nothing. The bot's own pick keeps its
// ordinary price: a flicker that saves its creature or repeats its
// enters trigger is priced elsewhere, or not at all.

// flickerValue prices one permanent pick whose entry declares a flicker.
// False when it declares none, the pick is the bot's own, or it is not on
// the battlefield.
func (p *Policy) flickerValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceFlickers || e == nil || !e.Flickers || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil {
		return 0, false
	}
	if c.Controller == st.me {
		v, ok := p.ownFlickerValue(st, c)
		return p.ownTappedFlicker(st, c, v, ok)
	}
	// #9691 (tapped_flicker.go): the teammate's, and a pick that comes
	// back tapped.
	if v, ok := p.mateFlickerValue(st, c); ok {
		return v, true
	}
	// #9690 (pending_answers.go): a teammate's Aura spell loses its host.
	undone := st.mateAuraWorth(p.cfg, c)
	// #10044 (flicker_fight_save.go): the fighter of a fight at the team.
	save := p.flickerFightSave(st, c)
	if c.IsToken {
		return st.cardTargetValue(p.cfg, c.InstanceID) - undone + save, true
	}
	return p.flickerTapValue(st, c) - undone + save, true
}

// ownFlickerValue prices a flicker of the bot's own permanent c
// (Config.OwnFlickersPriced, #7274, #3615 judged27). Eldrazi Confluence
// cast with all three flickers at the bot's own tapped Endbringer was
// +2.40, three flat own-permanent prices, though Endbringer has no enters
// trigger and came back as it left (judged-91a9b25e-1500-s2).
//
// A token does not come back (CR 111.7), so it costs what it is worth. A
// nontoken permanent comes back at once as a new object (CR 400.7): with
// no enters trigger to repeat, out of combat and with nothing on the stack
// harming it, it gains nothing. False (the ordinary own-permanent price)
// for anything else, where the flicker may be the point.
func (p *Policy) ownFlickerValue(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.OwnFlickersPriced {
		return 0, false
	}
	if c.IsToken {
		return -st.permanentValue(c), true
	}
	// #8372 (own_flicker_equipment.go): the bot's Equipment on it falls
	// off. #8223 (flicker_loss.go): its counters and the bot's Auras on it
	// are lost.
	loss := p.flickerEquipmentLoss(st, c) + p.flickerObjectLoss(st, c)
	// #8027, #8029 (own_flicker_gain.go): a save from the stack, an
	// enters trigger again.
	if v, ok := p.ownFlickerGain(st, c); ok {
		return v - loss, true
	}
	if c.AttackingTarget != "" || c.BlockingTarget != "" || entersRow(c) {
		if loss > 0 {
			return p.cfg.OwnPermanentTarget - loss, true
		}
		return 0, false
	}
	if _, ok := st.stackHarmTo(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack); ok {
		if loss > 0 {
			return p.cfg.OwnPermanentTarget - loss, true
		}
		return 0, false
	}
	return -loss, true
}

// entersRow reports whether c has a triggered row that reads a permanent
// entering, which a flicker of c could set off again.
func entersRow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "enters") {
			return true
		}
	}
	return false
}
