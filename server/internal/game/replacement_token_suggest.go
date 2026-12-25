package game

import (
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
)

// replacement_token_suggest.go — #7946: the order a CR 616.1 prompt
// suggests for a token creation, as replacement_order_suggest.go does for
// damage and counters.
//
// Xorn's "those tokens plus an additional Treasure" beside Doubling
// Season's "twice that many" is the case: the adder first makes four
// Treasures, the doubler first three. The player asked is the one the
// tokens are created under (CR 616.1, affectedPlayerForEvent), and the
// suggestion is the most tokens for them.
//
// Only declared multipliers (ModifyMultiply) and declared token adders
// (ModifyAddTokens) are played out. An adder is declared only for a token
// its controller is plainly better off having more of, so more is better
// only for the kinds the adders make: if another kind's count would change
// with the order (an effect that stops applying, CR 616.1f), or the order
// with the most tokens is not the most of every kind, nothing is
// suggested.

// suggestTokenOrderLocked is the order `chooser` is offered for the effects
// of a token creation's order prompt, with the reason, or nothing.
//
// Caller must hold g.mu (write): AppliesTo may fill layer caches.
func (g *Game) suggestTokenOrderLocked(ev *ReplacementEvent, applicable []activeReplacement, chooser uuid.UUID) ([]ReplacementEffectID, string) {
	if len(applicable) < 2 || len(applicable) > maxSuggestedReplacements || chooser == uuid.Nil || chooser != ev.TokenController {
		return nil, ""
	}
	effects := make([]activeReplacement, 0, len(applicable))
	added := map[string]bool{} // the kinds the adders make
	for _, a := range applicable {
		live, ok := g.liveReplacementSourceLocked(a)
		if !ok || !live.plainlyDeclared() {
			return nil, ""
		}
		switch m := live.effect.Modification; m.op {
		case modificationAddTokens:
			added[tokenKindKey(*m.token)] = true
		case modificationMultiply:
		default:
			return nil, ""
		}
		effects = append(effects, live)
	}

	var outcomes []map[string]int
	var orders [][]int
	order := make([]int, 0, len(effects))
	var walk func()
	walk = func() {
		if len(order) == len(effects) {
			outcomes = append(outcomes, g.playTokenOrderLocked(ev, effects, order))
			orders = append(orders, slices.Clone(order))
			return
		}
		for i := range effects {
			if slices.Contains(order, i) {
				continue
			}
			order = append(order, i)
			walk()
			order = order[:len(order)-1]
		}
	}
	walk()

	best, worst := 0, 0
	for i, got := range outcomes {
		if tokenTotal(got) > tokenTotal(outcomes[best]) {
			best = i
		}
		if tokenTotal(got) < tokenTotal(outcomes[worst]) {
			worst = i
		}
	}
	ids := make([]ReplacementEffectID, 0, len(effects))
	for _, i := range orders[best] {
		ids = append(ids, effects[i].id)
	}
	uniform := true
	for _, got := range outcomes {
		uniform = uniform && maps.Equal(got, outcomes[0])
		kinds := slices.Concat(slices.Collect(maps.Keys(got)), slices.Collect(maps.Keys(outcomes[best])))
		for _, kind := range kinds {
			n, most := got[kind], outcomes[best][kind]
			if n != most && !added[kind] {
				return nil, "" // a kind no adder makes changes with the order
			}
			if n > most {
				return nil, "" // the most tokens is not the most of every kind
			}
		}
	}
	if uniform {
		return ids, everyOrderSame
	}
	return ids, fmt.Sprintf("most tokens: %d instead of %d", tokenTotal(outcomes[best]), tokenTotal(outcomes[worst]))
}

// playTokenOrderLocked plays the effects on a copy of the creation in one
// order, skipping one that no longer applies when it is reached (CR
// 616.1f), and counts what it makes by kind.
func (g *Game) playTokenOrderLocked(ev *ReplacementEvent, effects []activeReplacement, order []int) map[string]int {
	probe := ev.modificationProbe()
	for _, i := range order {
		e, source := effects[i].effect, effects[i].source
		if e.AppliesTo != nil && !e.AppliesTo(probe, g, source) {
			continue
		}
		e.Modification.Apply(probe)
	}
	out := map[string]int{}
	for _, grp := range probe.TokenGroups {
		if grp.Count > 0 {
			out[tokenKindKey(grp.Template)] += grp.Count
		}
	}
	return out
}

// tokenKindKey is what tells two kinds of token apart for the count: the
// catalog token's key, or its printed name and type line.
func tokenKindKey(c Card) string {
	if c.TokenKey != "" {
		return c.TokenKey
	}
	return c.Name + "\x00" + c.TypeLine
}

func tokenTotal(kinds map[string]int) int {
	n := 0
	for _, k := range kinds {
		n += k
	}
	return n
}
