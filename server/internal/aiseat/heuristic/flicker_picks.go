package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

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
	if c == nil || c.Controller == st.me {
		return 0, false
	}
	if c.IsToken {
		return st.cardTargetValue(p.cfg, c.InstanceID), true
	}
	return 0, true
}
