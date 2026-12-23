package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_rest.go — Config.DestroyRestKeepsBest (data51): Duneblast's
// "Choose up to one creature. Destroy the rest." asks its caster, as it
// resolves, which creature stays, from every creature on the battlefield
// (an own_permanents pick of zero or one). The cast is priced as a sweep
// that spares part of the bot's own board (Purpose.Sweep.Partial, ADR
// 0126 §6), but no reader priced the pick itself: every answer was
// "unrecognised choice" and the first, "choose nothing", won, so the bot
// destroyed every creature it had. data51's seed 7540203 (seating B, turn
// 14) did so over Ironsoul Enforcer 5/5 and Scuttling Doom Engine 3/6.
//
// With the switch on, a creature of the bot's own that it names is priced
// at what losing it would cost (sacrificeLoss: it is destroyed otherwise);
// an opponent's is priced below nothing, at its board value, since naming
// it spares it. An indestructible creature survives either way, so naming
// it is worth nothing. "Choose nothing" stays at 0.

// destroyRestMarker is what such a question carries after what is chosen.
const destroyRestMarker = "; destroy the rest"

// destroyRestKeepValue prices one answer to the bot's own "choose …;
// destroy the rest" pick. ok is false with the switch off or for any
// other prompt.
func (p *Policy) destroyRestKeepValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.DestroyRestKeepsBest || ch == nil || ch.Kind != choiceOwnPermanents || ch.Chooser != st.me || !strings.Contains(ch.Reason, destroyRestMarker) {
		return 0, false
	}
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil {
			for i := range ch.Options {
				if ch.Options[i].InstanceID == id {
					c = &ch.Options[i]
					break
				}
			}
		}
		if c == nil || hasKeyword(c, "indestructible") {
			continue
		}
		if c.Controller == st.me {
			v += st.sacrificeLoss(p.cfg, c)
		} else {
			v -= st.permanentValue(c)
		}
	}
	return v, true
}
