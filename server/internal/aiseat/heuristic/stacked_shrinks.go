package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// stacked_shrinks.go is #7086's Config.StackShrinkPicks: the picks of one
// move that each take toughness from the same opposing creature until end
// of turn add up.
//
// Eldrazi Confluence may choose "target creature gets +3/-3 until end of
// turn" three times. temporaryHarmValue prices each pick on its own: a
// -3 that does not kill is worth nothing, so three -3s on a 7/8 Benthic
// Anomaly were worth nothing, and the bot spread them over two creatures
// and killed neither (precon 54505 A, T5). The toughness each pick takes
// is summed per creature, and the creature is priced once, as removed
// when the sum kills it (shrinkKills: CR 704.5f, 704.5g).

// stackedShrinks is, for each opposing creature that two or more of the
// move's picks shrink until end of turn, the sum of the toughness they
// take. Nil with the switch off or when no creature is picked twice.
func (p *Policy) stackedShrinks(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) map[string]int {
	if !p.cfg.StackShrinkPicks || len(targets) < 2 {
		return nil
	}
	sum := map[string]int{}
	n := map[string]int{}
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		e := entryOf(t)
		if e == nil || e.UntilEndOfTurn != targetHarm || e.Pump == nil || e.Pump.Toughness >= 0 {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) {
			continue
		}
		sum[t.ID] += e.Pump.Toughness
		n[t.ID]++
	}
	var out map[string]int
	for id, k := range n {
		if k < 2 {
			continue
		}
		if out == nil {
			out = map[string]int{}
		}
		out[id] = sum[id]
	}
	return out
}

// stackedShrinkValue prices a pick of a creature in stacked (from
// stackedShrinks): the first pick of it is the whole sum's price, each
// later one nothing. ok is false for a creature not in stacked.
func (p *Policy) stackedShrinkValue(st *state, t targetRef, e *protocol.TargetPurposeView, stacked map[string]int, done map[string]bool) (float64, bool) {
	total, ok := stacked[t.ID]
	if !ok || e == nil || e.Pump == nil {
		return 0, false
	}
	if done[t.ID] {
		return 0, true
	}
	done[t.ID] = true
	pump := *e.Pump
	pump.Toughness = total
	return p.temporaryHarmValue(st, st.bf[t.ID], &pump), true
}
