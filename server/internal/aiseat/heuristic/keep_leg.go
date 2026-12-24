package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_leg.go is Config.PriceKeepLegs (#7768, judged54): The Eternal
// Wanderer's −4 ("For each player, choose a creature that player controls.
// Each player sacrifices all creatures they control not chosen this way.")
// asks its controller one question per player, "… choose the creature
// that player keeps": a their_permanents leg for each opponent and an
// own_permanents leg for the bot. No reader priced either. Every answer
// scored "unrecognised choice", so the battlefield's order chose, and
// seed 7854301's round 8 left one opponent Mondrak, Glory Dominus and
// another Purphoros, God of the Forge where a 1/1 token was on offer in
// each leg. Unstable Glyphbridge asks the same question.
//
// With the switch on, an opponent's kept creature is priced at minus its
// board value (the bot wants them to keep their least) and the bot's own
// at what losing it would cost (it keeps its best). #7700's copy legs
// (Benthic Anomaly) carry a copy destination, not this marker, and are
// unchanged. Off (the baseline and the arena's
// `heuristic-without:PriceKeepLegs`), the first listed is named, as
// before.

// keepLegMarker is what a per-player keep question says.
const keepLegMarker = "that player keeps"

// keepLegValue prices one answer to a "… that player keeps" leg. ok is
// false with the switch off or for any other prompt.
func (p *Policy) keepLegValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceKeepLegs || ch == nil || ch.Chooser != st.me || !strings.Contains(ch.Reason, keepLegMarker) {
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
		if c == nil {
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
