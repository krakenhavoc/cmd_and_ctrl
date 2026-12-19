package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plus_minus_x.go — #6809: Chatterfang, Squirrel General's "{B}, Sacrifice
// X Squirrels: Target creature gets +X/-X until end of turn." priced by
// the announced X.
//
// The row declares its pick a benefit until end of turn with no amount
// (BenefitUntilEOT(0, 0, 0)), since the direction depends on whose
// creature it picks. So an opposing creature was priced as a gift and the
// bot's own as a pump of nothing, and the row was never used in 1,086
// offers of #3615 round 11's scan: a Squirrel engine's removal never
// fired.
//
// With Config.PricePlusMinusX, a row whose label gives its target
// "+X/-X until end of turn" with X announced is priced pick by pick, as
// #6715's dropUnkilledShrinks reads "+X/+X or -X/-X" off the label: an
// opposing creature whose toughness is at most X dies (CR 704.5f, so
// indestructible does not save it) and is worth its removal price; one
// that survives is worth nothing (the power it gains is ignored, so the
// price is a ceiling there); the bot's own creature that dies costs what
// it is worth, and one that survives is worth nothing. The X Squirrels
// sacrificed are charged as before (sacrificeCost).

// plusMinusX matches a row that gives its target "+X/-X until end of
// turn" with X the activation's own.
var plusMinusX = regexp.MustCompile(`target creature gets [+]x/[-−]x until end of turn`)

// plusMinusXPicks prices the card picks of a "+X/-X" row at X and drops
// them from the picks still to price. ok is false for any other row.
func (st *state) plusMinusXPicks(cfg Config, row *protocol.ActivatedAbilityView, x int, targets []targetRef) ([]targetRef, float64, bool) {
	if !cfg.PricePlusMinusX || row == nil || !plusMinusX.MatchString(strings.ToLower(row.Label)) {
		return targets, 0, false
	}
	var v float64
	var rest []targetRef
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) {
			rest = append(rest, t)
			continue
		}
		dies := x >= effectiveToughness(c)
		switch {
		case !dies:
		case c.Controller == st.me && !st.passesAway(c):
			v -= st.hostWorth(cfg, c)
		default:
			v += st.cardTargetValue(cfg, c.InstanceID)
		}
	}
	return rest, v, true
}
