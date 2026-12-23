package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spared_pick.go is Config.PriceSparedPicks (#7485, data51): Duneblast's
// "Choose up to one creature. Destroy the rest." reaches its caster as an
// own_permanents pick of zero or one over every creature on the
// battlefield, "Duneblast — choose up to one creature; destroy the rest".
// No reader priced it: every answer scored 0 ("unrecognised choice") and
// the first, "choose nothing", won, so the caster destroyed its own whole
// board (seed 7540203 B, T14: twelve creatures, Ironsoul Enforcer among
// them). The cast is priced as a sweep that spares part of the caster's
// board (Purpose.Sweep.Partial, ADR 0126 §6), so the answer now spares
// what the cast expected.
//
// With the switch on, a question carrying SparedPickMarker prices each
// answer by what naming the creature saves from the destruction:
//   - the bot's own creature: what losing it costs (sacrificeLoss), the
//     same price a sacrifice of it pays;
//   - an opponent's: below nothing, by what its removal is worth
//     (cardTargetValue), so it never beats sparing nothing;
//   - an indestructible one: nothing, as it survives either way;
//   - "choose nothing": 0.
//
// #7401's keepPickValue reads "… to keep; …" questions, which name the
// chooser's own permanents only; this one names any creature.

// SparedPickMarker is what a "choose …; destroy the rest" own_permanents
// question carries after its choice: Duneblast's. Exported for the test
// that pins the card's wording.
const SparedPickMarker = "; destroy the rest"

// isSparedPick reports whether own_permanents prompt ch names the
// creatures a destruction spares.
func isSparedPick(ch *protocol.PendingChoiceView) bool {
	return ch != nil && ch.Kind == choiceOwnPermanents && strings.HasSuffix(ch.Reason, SparedPickMarker)
}

// sparedPickValue scores one answer to a spared pick: the sum over the
// creatures it names of what sparing each saves. ok is false when the
// switch is off or the prompt is not a spared pick.
func (p *Policy) sparedPickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceSparedPicks || !isSparedPick(ch) {
		return 0, false
	}
	var v float64
	for _, id := range named {
		v += p.sparedValue(st, ch, id)
	}
	return v, true
}

// sparedValue is what sparing the creature id from "destroy the rest"
// is worth to the bot.
func (p *Policy) sparedValue(st *state, ch *protocol.PendingChoiceView, id string) float64 {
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
		return 0
	}
	if c.Controller == st.me {
		return st.sacrificeLoss(p.cfg, c)
	}
	// An opponent's creature it would have destroyed: never better than
	// sparing nothing.
	return -max(st.cardTargetValue(p.cfg, id), 0.01)
}
