package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_block.go is #7226's Config.BlockForCrown: a block that keeps
// the monarch or the initiative is worth the crown.
//
// Any combat damage to the monarch makes the attacking player the
// monarch (CR 725.2), and the same holds for the initiative (CR
// 726.3a). The block scorer priced only the creature exchange and the
// life, so at 36 life against one 4/4 token the bot passed with a 4/4
// trade on offer and handed the crown over (seed 310014, turn 6).
//
// With the switch on, a block that turns an attacker at the bot from
// connecting to stopped is credited CrownCards cards for each crown the
// bot holds, but only when every other attacker that would still connect can
// be stopped too: each gets a blocker of its own from the bot's offered
// single blocks, none of them the creatures this block uses. When some
// attacker gets through whatever the bot does (two attackers and one
// blocker, seed 310013 turn 8), the crown is lost anyway and nothing is
// credited. Blocks are declared one at a time, so each block of a set
// that keeps the crown earns it in its own decision.

// crownKeptValue is the crown credit for a block that adds adding to the
// blockers have on atk, making gang.
func (p *Policy) crownKeptValue(st *state, moves []legal.Move, incoming map[string]*protocol.CardView, atk *protocol.CardView, have, gang, adding []*protocol.CardView) float64 {
	if !p.cfg.BlockForCrown {
		return 0
	}
	n := crownsHeld(st.view, st.me)
	if n == 0 || p.blockConnects(atk, have) <= 0 || p.blockConnects(atk, gang) > 0 {
		return 0
	}
	// The other attackers that still connect.
	var open []string
	for id, c := range incoming {
		if id == atk.InstanceID {
			continue
		}
		if p.blockConnects(c, blockersOn(st, id)) > 0 {
			open = append(open, id)
		}
	}
	if len(open) > 0 && !p.crownCover(st, moves, incoming, open, adding) {
		return 0
	}
	return float64(n) * p.cfg.CrownCards * st.w.Hand
}

// crownCover reports whether each attacker in open can get a blocker of
// its own, from the single-creature blocks on offer that stop it, none of
// them a creature in used. Bipartite matching by augmenting paths; the
// order is sorted so no map order reaches the answer.
func (p *Policy) crownCover(st *state, moves []legal.Move, incoming map[string]*protocol.CardView, open []string, used []*protocol.CardView) bool {
	taken := map[string]bool{}
	for _, c := range used {
		taken[c.InstanceID] = true
	}
	need := map[string]bool{}
	for _, id := range open {
		need[id] = true
	}
	stops := map[string][]string{}
	for i := range moves {
		if moves[i].Kind != legal.KindBlock {
			continue
		}
		a, add := st.blockOffer(moves, i)
		if a == nil || len(add) != 1 || !need[a.InstanceID] || taken[add[0].InstanceID] {
			continue
		}
		have := blockersOn(st, a.InstanceID)
		if p.blockConnects(incoming[a.InstanceID], append(append([]*protocol.CardView(nil), have...), add[0])) > 0 {
			continue
		}
		stops[a.InstanceID] = append(stops[a.InstanceID], add[0].InstanceID)
	}
	sort.Strings(open)
	match := map[string]string{} // blocker -> attacker
	var try func(a string, seen map[string]bool) bool
	try = func(a string, seen map[string]bool) bool {
		for _, b := range stops[a] {
			if seen[b] {
				continue
			}
			seen[b] = true
			if cur, ok := match[b]; !ok || try(cur, seen) {
				match[b] = a
				return true
			}
		}
		return false
	}
	for _, a := range open {
		if !try(a, map[string]bool{}) {
			return false
		}
	}
	return true
}
