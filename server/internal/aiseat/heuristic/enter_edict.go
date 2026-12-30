package heuristic

import (
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_edict.go is Config.PriceEnterEdicts (#7653): a creature whose
// enters trigger makes each player, or each opponent, sacrifice a creature
// is priced with the creatures that takes.
//
// judged-57eab042-1753-s1: Merciless Executioner ("each player sacrifices
// a creature") faced two opponents whose only creatures were a 5/5 and a
// commander, and the bot had a Human token to give up. It cast Vindictive
// Vampire, whose body and drain row priced higher. #7040's removal price
// reads a declared count of picked removals, and an edict picks nothing.
//
// The row declares only that it removes, with no target (isEdict), so who
// sacrifices and what are read off its label, as edict_row.go reads an
// activated one. The view doesn't say when a triggered row fires unless it
// declares so. A row that declares a firing, a death payoff or its source's
// own death is not read, nor is a label with a further condition ("with
// the greatest power", "that dealt combat damage to you"), nor a Saga's
// chapter. What is left in the catalog is enters triggers, and Lurking
// Spinecrawler's cast trigger, which a cast fires as well.
//
// Each opponent gives up its cheapest creature that qualifies, its own
// choice, as edictValue prices one. "Each player" costs the bot the
// cheapest of its own, the entering creature among them.

// enterEdict is what one such row says.
type enterEdict struct {
	// everyone is "each player": the bot sacrifices too.
	everyone bool
	// nontoken and walkers are what may be sacrificed: "a nontoken
	// creature", "a creature or planeswalker". nonartifact is The Pit's
	// "a nonartifact creature" (#8337, chaos_edict.go).
	nontoken, walkers, nonartifact bool
}

// parseEnterEdict reads label as an edict's effect, false for any other.
func parseEnterEdict(label string) (enterEdict, bool) {
	var e enterEdict
	s := strings.TrimSuffix(strings.ToLower(label), ".")
	switch {
	case strings.HasPrefix(s, "each player sacrifices a "):
		e.everyone = true
		s = strings.TrimPrefix(s, "each player sacrifices a ")
	case strings.HasPrefix(s, "each opponent sacrifices a "):
		s = strings.TrimPrefix(s, "each opponent sacrifices a ")
	default:
		return e, false
	}
	if rest, ok := strings.CutPrefix(s, "nontoken "); ok {
		e.nontoken, s = true, rest
	}
	if rest, ok := strings.CutPrefix(s, "nonartifact "); ok {
		e.nonartifact, s = true, rest
	}
	s, ok := strings.CutPrefix(s, "creature")
	if !ok {
		return e, false
	}
	if rest, ok := strings.CutPrefix(s, " or planeswalker"); ok {
		e.walkers, s = true, rest
	}
	s = strings.TrimPrefix(s, " of their choice")
	// What follows a semicolon is a second effect, not a condition.
	return e, s == "" || strings.HasPrefix(s, ";")
}

// takes reports whether c may be sacrificed to e.
func (e enterEdict) takes(c *protocol.CardView) bool {
	if e.nontoken && c.IsToken {
		return false
	}
	if e.nonartifact && isType(c, "artifact") {
		return false
	}
	return isCreature(c) || (e.walkers && isType(c, "planeswalker"))
}

// enterEdictValue is what the enters edicts of creature card c are worth
// to the bot as it casts it. body is what c's own body is worth, the most
// an "each player" edict can cost.
func (p *Policy) enterEdictValue(st *state, c *protocol.CardView, body float64) float64 {
	if !p.cfg.PriceEnterEdicts || c == nil || c.Unimplemented || !isCreature(c) || isType(c, "saga") {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || r.Dies || pp == nil || pp.Fires != "" || pp.DeathPayoff || !isEdict(pp) {
			continue
		}
		e, ok := parseEnterEdict(r.Label)
		if !ok {
			continue
		}
		for _, o := range st.opps {
			if o.Life <= 0 {
				continue
			}
			least := math.Inf(1)
			for _, b := range st.bfCards() {
				if b.Controller != o.ID || !e.takes(b) {
					continue
				}
				if isCreature(b) {
					least = min(least, st.w.CombatValue(b))
				} else {
					least = min(least, st.permanentValue(b))
				}
			}
			if !math.IsInf(least, 1) {
				v += least
			}
		}
		if e.everyone {
			own := body
			for _, b := range st.bfCards() {
				id := b.InstanceID
				if b.Controller == st.me && e.takes(b) {
					own = min(own, p.sacrificeCost(st, []string{id}))
				}
			}
			v -= own
		}
		// data119 (team_losses.go): and what it takes from the teammate.
		v -= p.mateEdictLoss(st, e)
	}
	return v
}
