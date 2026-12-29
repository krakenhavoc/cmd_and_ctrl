package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// autotap_held_float.go — #7905 (owner decision, 2026-12-24, ADR 0136's
// amendment of that date): the held-cards judge counts the mana a payment
// leaves floating toward a held card the player could cast in the same
// step.
//
// The judge planned each held card from the untapped sources alone ("the
// floating pool is the payment's"), and #6933 scored a plan that floats
// mana as worse. So Simic Signet, a Swamp and Sol Ring paying {1}{U} tapped
// the Swamp into the Signet and stranded a held {1}{G}, where Sol Ring
// funding the Signet floats the {G} that, with the Swamp, pays it. The pool
// empties as the step ends (CR 500.4), so the floating mana counts only for
// a held card that could be cast before then (heldCard.now): any card at
// instant speed, and a sorcery-speed card in its player's own main phase.
// A card held for a later step reads the untapped sources alone, as
// before.
//
// ORDERING ONLY, as every held-cards rule: it changes which plan of the
// same cost a payment picks, never whether the payment is made, and every
// comparison still asks heldThrift.noDearerThan.

// floatAfter is the mana `plan` leaves in the pool once it has paid
// `cost`, one entry of options per mana: what its sources make, less the
// mana that funds a costed entry, less the cost itself. Coloured pips are
// paid first, each from the mana with the fewest options that pays it,
// then the generic part, in the pool's own order (tap76). Nil when the plan
// floats nothing, or when it books a source the check can't read (one
// missing from `sources`, a source that makes several of one pick, a
// costed plan whose slots are not all booked): such a plan counts no
// floating mana, as before.
//
// tap78 (#8987): for a cast, `keep` is the colours its held cards need
// (keepFromHeld), which the pool's spend pays the generic part with
// last, as spendGenericKeeping does.
//
// tap120 (#9947): and `keepC`, the {C} its held cards need
// (keepColourlessFromHeld), held back the same way after the kept
// colours, so a plan floating {C} and {W} that pays {1} leaves the {C}
// for a held Eldritch Immunity, as the pool does (#9822). `kept` is the
// payer's step-end forecast (ManaSpendContext.poolKeeps, #9877): within
// each of those groups the generic part, and a hybrid pip among mana of
// as many options, takes mana the step's end empties before mana that
// lasts (spendGenericLasting, hybridLasting). Nil reads nothing lasts.
func floatAfter(plan tapPlan, sources []tapSource, cost ParsedCost, keep [5]int, keepC int, kept *stepEndKeep) [][]string {
	out := floatAfterAsPrinted(plan, sources, cost, keep, keepC, kept)
	// tap80 (#9052): the pool may pay a twobrid pip as two generic to
	// keep its colour for a held card; the judge reads the same choice.
	if alt, ok := twobridKeptAsGeneric(cost, keep); ok {
		if f := floatAfterAsPrinted(plan, sources, alt, keep, keepC, kept); f != nil && floatKeepCoverage(f, keep) > floatKeepCoverage(out, keep) {
			return f
		}
	}
	return out
}

// floatAfterAsPrinted is floatAfter with each twobrid pip paid in its
// colour.
func floatAfterAsPrinted(plan tapPlan, sources []tapSource, cost ParsedCost, keep [5]int, keepC int, kept *stepEndKeep) [][]string {
	costed := false
	for _, e := range plan {
		costed = costed || e.Costed
	}
	var made [][]string
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if !ok {
			return nil
		}
		for _, slot := range s.Slots {
			if slot.Amounts != nil || slot.Distinct > 0 {
				return nil
			}
		}
		if len(e.Slots) == len(s.Slots) && len(e.Slots) > 0 {
			for i, ps := range e.Slots {
				switch {
				case ps.Funds:
				case ps.Color != "":
					made = append(made, []string{ps.Color})
				default:
					made = append(made, s.Slots[i].Options)
				}
			}
			continue
		}
		if costed {
			return nil
		}
		if e.OneColor != "" || len(e.DifferentColors) > 0 {
			return nil
		}
		for _, slot := range s.Slots {
			made = append(made, slot.Options)
		}
	}
	if len(made) <= cost.Generic+len(cost.Required) {
		return nil
	}
	taken := make([]bool, len(made))
	reqs := append([]ColorRequirement(nil), cost.Required...)
	sort.SliceStable(reqs, func(a, b int) bool { return len(reqs[a].Options) < len(reqs[b].Options) })
	// tap80 (#9052): a twobrid pip takes its colour after every plain
	// pip, and is paid as its two generic when no mana of its colour is
	// left, as the pool pays it (#4177, foldUnpaidTwobrid). It used to
	// count no floating mana at all.
	sort.SliceStable(reqs, func(a, b int) bool { return !reqs[a].isTwobrid() && reqs[b].isTwobrid() })
	generic := cost.Generic
	// tap84 (#9303): a hybrid pip takes, of the mana with the fewest
	// options, a colour no held card needs first, as the pool's
	// hybridKept pays it.
	keeps := func(opts []string) bool {
		k := strings.Index("WUBRG", opts[0])
		return len(opts) == 1 && len(opts[0]) == 1 && k >= 0 && keep[k] > 0
	}
	// tap120 (#9947): mana of one colour the payer's pool keeps past this
	// step's end. A plan's fresh mana carries no mark, so its colour
	// decides, as sweepToken reads an unmarked token.
	lasts := func(opts []string) bool {
		return kept != nil && len(opts) == 1 && kept.lasts(ManaToken{Color: opts[0]})
	}
	for _, r := range reqs {
		hybrid := !r.AnyMana && len(r.Options) > 1
		pick := -1
		for i, opts := range made {
			if taken[i] || !optionsMeet(opts, r.Options) {
				continue
			}
			if pick < 0 || len(opts) < len(made[pick]) ||
				(hybrid && len(opts) == len(made[pick]) && keeps(made[pick]) && !keeps(opts)) ||
				// tap120 (#9947): then, as the pool's hybridLasting, mana
				// that empties before mana that lasts, never at the cost
				// of a held colour.
				(hybrid && len(opts) == len(made[pick]) && keeps(made[pick]) == keeps(opts) && lasts(made[pick]) && !lasts(opts)) {
				pick = i
			}
		}
		if pick < 0 && r.isTwobrid() && !r.AnyMana {
			generic += r.NumericAlt
			continue
		}
		if pick < 0 {
			return nil
		}
		taken[pick] = true
	}
	// tap76 (#8734): the generic part in the order the pool's own spend
	// pays it (SpendPreserveColors): colourless first, then W U B R G, and
	// mana the executor may still make in more than one colour last. The
	// first mana met used to pay it, so the judge read Thran Dynamo's {C}
	// as floating where the pool spends it first and floats the colour.
	//
	// tap120 (#9947): as spendGenericKeeping, the held-back mana goes in
	// two groups after the rest: the kept colours, then the kept {C}; and
	// inside each group mana that lasts past the step goes after mana
	// that empties (spendGenericLasting).
	var left [5]int
	leftC := 0
	rank := func(opts []string) int {
		if len(opts) != 1 {
			return 100
		}
		group, base := 0, 0
		if k := strings.Index("WUBRG", opts[0]); opts[0] != "C" {
			base = 1 + k
			if k >= 0 && left[k] <= keep[k] {
				group = 20
			}
		} else if leftC <= keepC {
			group = 40
		}
		if lasts(opts) {
			base += 6
		}
		return group + base
	}
	for n := generic; n > 0; n-- {
		left, leftC = [5]int{}, 0
		for i, opts := range made {
			if taken[i] || len(opts) != 1 {
				continue
			}
			if opts[0] == "C" {
				leftC++
			} else if k := strings.Index("WUBRG", opts[0]); k >= 0 && len(opts[0]) == 1 {
				left[k]++
			}
		}
		pick := -1
		for i, opts := range made {
			if taken[i] {
				continue
			}
			if pick < 0 || rank(opts) < rank(made[pick]) {
				pick = i
			}
		}
		if pick < 0 {
			return nil
		}
		taken[pick] = true
	}
	var out [][]string
	for i, opts := range made {
		if !taken[i] {
			out = append(out, opts)
		}
	}
	return out
}

// optionsMeet reports whether a mana that may be any of `made` can pay a
// pip that takes any of `want`.
func optionsMeet(made, want []string) bool {
	for _, m := range made {
		for _, w := range want {
			if m == w {
				return true
			}
		}
	}
	return false
}

// heldFloatCap bounds the costs lessFloat returns for one held card.
const heldFloatCap = 8

// lessFloat is `cost` with the floating mana `float` spent on it, one
// symbol per mana: a coloured pip it pays, or one generic. Each way to
// spend it is one cost, with no duplicates, at most heldFloatCap of them;
// mana that pays nothing in the cost is left unspent.
func lessFloat(cost ParsedCost, float [][]string) []ParsedCost {
	var out []ParsedCost
	seen := map[string]bool{}
	var walk func(c ParsedCost, rest [][]string)
	walk = func(c ParsedCost, rest [][]string) {
		if len(out) >= heldFloatCap {
			return
		}
		if len(rest) == 0 {
			if key := c.String(); !seen[key] {
				seen[key] = true
				out = append(out, c)
			}
			return
		}
		spent := false
		for _, next := range lessEachColoredSymbol(c, rest[0]) {
			spent = true
			walk(next, rest[1:])
		}
		if next, ok := lessOneSymbol(c, rest[0]); ok {
			spent = true
			walk(next, rest[1:])
		}
		if !spent {
			walk(c, rest[1:])
		}
	}
	walk(cost, float)
	return out
}

// paidWithX is `cost` at X = `x`, for heldJudge.paid.
func paidWithX(cost ParsedCost, x int) *ParsedCost {
	c := cost.SettleX(x)
	return &c
}

// heldNowLocked reports whether `controller` could cast `c`, held in
// `zone`, in the current step, before the mana pool empties (CR 500.4):
// at instant speed (heldInstantSpeedLocked), or in their own main phase.
//
// Caller must hold g.mu.
func (g *Game) heldNowLocked(controller uuid.UUID, c *Card, zone ZoneKind) bool {
	return g.inOwnMainPhaseLocked(controller) || g.heldInstantSpeedLocked(controller, c, zone)
}

// inOwnMainPhaseLocked reports whether it is `controller`'s turn (their
// team's, under shared team turns: tap67, #8599) and a
// main phase, an added one included.
//
// Caller must hold g.mu.
func (g *Game) inOwnMainPhaseLocked(controller uuid.UUID) bool {
	return g.IsActiveTeamPlayerLocked(controller) && PhaseKindOf(PhaseOf(g.Turn.Step)) == PhaseKindMain
}
