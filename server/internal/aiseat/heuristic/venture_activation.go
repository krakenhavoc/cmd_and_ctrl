package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_activation.go is Config.PriceVentureActivations (#8338): an
// activation that sets off one of the bot's own venture triggers adds the
// venture it makes, the way venture_conditions.go prices the cast of the
// card that holds the trigger.
//
// venture_conditions.go counts Thorough Investigation's and Immovable
// Rod's ventures when the card is cast. Once it is on the battlefield,
// the move that makes the venture was priced without it:
//
//   - a Clue sacrificed while the bot controls a "whenever you sacrifice a
//     Clue, venture" row (Thorough Investigation, `you_sacrifice_clue`):
//     one venture for each such row and each of the bot's Clues the move
//     sacrifices, as a cost or as the row's own source;
//   - a row whose cost taps a source that ventures when it untaps
//     (Immovable Rod's {3}{W}, {T}, `self_untaps`): one venture, made at
//     the bot's next untap step. The bot always names its own permanents
//     to untap (choices.go, CR 502.3), so the cast's half a firing is a
//     whole one here.
//
// Each venture is priced at PriceVentures' room (venture_value.go), so the
// switch adds nothing with PriceVentures off.

// ventureActivationValue is what the activation of src's row adds for the
// ventures it sets off; sacrificed is the move's sacrifice_ids.
func (p *Policy) ventureActivationValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, sacrificed []string) float64 {
	if !p.cfg.PriceVentureActivations || src == nil || row == nil || src.Controller != st.me {
		return 0
	}
	n := 0
	if clues := st.ownCluesSacrificed(src, row, sacrificed); clues > 0 {
		n += clues * st.ownVentureRows("you_sacrifice_clue")
	}
	if row.TapCost {
		n += ventureRowsOn(src, "self_untaps")
	}
	return p.ventureValue(st, n)
}

// ownCluesSacrificed is how many of the bot's Clues the activation of
// src's row sacrifices: its source, when the row sacrifices it, and the
// Clues its cost names.
func (st *state) ownCluesSacrificed(src *protocol.CardView, row *protocol.ActivatedAbilityView, sacrificed []string) int {
	n := 0
	if row.SacrificeSelf && hasSubtype(src.TypeLine, "clue") {
		n++
	}
	for _, id := range sacrificed {
		if id == src.InstanceID && row.SacrificeSelf {
			continue
		}
		if c := st.bf[id]; c != nil && c.Controller == st.me && hasSubtype(c.TypeLine, "clue") {
			n++
		}
	}
	return n
}

// ownVentureRows is the ventures the bot's permanents' triggered rows
// declare at the frequency fires.
func (st *state) ownVentureRows(fires string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me {
			n += ventureRowsOn(c, fires)
		}
	}
	return n
}

// ventureRowsOn is the ventures c's triggered rows declare at the
// frequency fires.
func ventureRowsOn(c *protocol.CardView, fires string) int {
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == fires && r.Purpose.FiresIf == "" && r.Purpose.Ventures > 0 {
			n += r.Purpose.Ventures
		}
	}
	return n
}
