package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_returns.go is Config.DrainCountsReturns (#7737): the death count
// (death_drain.go) brings back the creature cards a dying body's leave
// trigger returns from the graveyard.
//
// judged-ef0fdf40-1387-s3: Reveillark, Teysa Karlov, Carrion Feeder,
// Mirkwood Bats and Midnight Reaper on the battlefield, heuristic0 on 12.
// Sacrificing Reveillark triggers its leave ability twice under Teysa and
// returns Blood Artist, Cruel Celebrant, Elas il-Kor and one more; each
// sacrifice after that drains heuristic0 for 6, so two more are the kill.
// The count worked from a fixed set of bodies, so it saw 8 of the 12 and
// the bot passed.
//
// A triggered row that fires on its source leaving (or dying) and
// declares a graveyard_return of creature cards to the battlefield
// (Reveillark: two, power 2 or less) makes its body a returner. With the
// switch on, the bot's creature cards in its graveyard that the return
// can take join the count as pending bodies, each card once across every
// returner: those with a drain row first, then the most valuable. They
// hold no place until their returner dies; its death then brings back
// its cards times its death multiplier (Teysa's extra trigger), and they
// die after it in death order. A returned body's own return is not
// counted, so the count always ends. A returner dies first among its
// rank, so the bot sacrifices it first.

// returnsOf is what c's own leave or dies trigger returns: creature cards
// to the battlefield, how many per firing and the most power one may
// have (0: any).
func returnsOf(c *protocol.CardView) (cards, maxPower int) {
	if c == nil || c.Unimplemented {
		return 0, 0
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.OncePerTurn || (pp.Fires != "self_leaves" && pp.Fires != "self_dies") {
			continue
		}
		gr := pp.GraveyardReturn
		if gr == nil || gr.Kind != "creature" || gr.ToHand || gr.Cards <= 0 {
			continue
		}
		cards += gr.Cards
		if gr.MaxPower > 0 && (maxPower == 0 || gr.MaxPower < maxPower) {
			maxPower = gr.MaxPower
		}
	}
	return cards, maxPower
}

// withReturns is bodies with each returner marked and the graveyard
// cards it can bring back appended as pending bodies.
func (st *state) withReturns(bodies []drainBody) []drainBody {
	if st.seat == nil {
		return bodies
	}
	extra := 0
	for i := range bodies {
		extra += bodies[i].extra
	}
	used := map[string]bool{}
	var out []drainBody
	for i := range bodies {
		c := st.bf[bodies[i].id]
		if !bodies[i].creature || c == nil {
			continue
		}
		n, maxPower := returnsOf(c)
		if n == 0 {
			continue
		}
		var cands []*protocol.CardView
		for j := range st.seat.Graveyard.Cards {
			g := &st.seat.Graveyard.Cards[j]
			if used[g.InstanceID] || g.Unimplemented || !isCreature(g) || g.InstanceID == "" || (maxPower > 0 && g.Power > maxPower) {
				continue
			}
			cands = append(cands, g)
		}
		vals := make(map[string]float64, len(cands))
		rows := make(map[string]int, len(cands))
		for _, g := range cands {
			vals[g.InstanceID] = st.permanentValue(g)
			for _, r := range deathDrainRows(g) {
				rows[g.InstanceID] += r.each + r.target
			}
		}
		sort.SliceStable(cands, func(a, b int) bool {
			ga, gb := cands[a].InstanceID, cands[b].InstanceID
			if rows[ga] != rows[gb] {
				return rows[ga] > rows[gb]
			}
			return vals[ga] > vals[gb]
		})
		take := min(len(cands), n*(1+extra))
		if take == 0 {
			continue
		}
		if out == nil {
			out = append(make([]drainBody, 0, len(bodies)+take), bodies...)
		}
		out[i].returns = n
		for _, g := range cands[:take] {
			used[g.InstanceID] = true
			d := st.bodyOf(g)
			d.pending, d.by = true, i
			out = append(out, d)
		}
	}
	if out == nil {
		return bodies
	}
	return out
}
