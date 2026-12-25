package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_grid.go — #7962: answeredCrackKillsNow's crack-backs, read once.
//
// answeredCrackKillsNow asks crackKills of one opposing swing and one
// home, less the blocker an answer takes and, for an answer that taps or
// sacrifices its source, less that source from the swing. Each ask
// re-tested every attacker against every blocker (couldBlock), and on a
// crowded board it asked once per answerable blocker per answering row.
//
// A crackGrid tests each pair once and keeps the answers per removal.
// It also skips the matchings it can prove: crackBackPower's matchBlocks
// is the greedy, biggest attacker first, over augmenting paths, which
// finds the most power any set of blocks can hold (the attackers a
// matching covers form a matroid, so the greedy is optimal). A blocker
// that one best matching leaves unused can go without the held power
// falling: that matching still stands without it. So only a blocker the
// matching uses needs a new matching, and every answer is the one
// crackKills gives.

// crackGrid is one swing and one home with their crack-back blocks.
type crackGrid struct {
	st              *state
	attackers, home []*protocol.CardView
	// holds is, per attacker, the home indexes crackBackBlocks says
	// hold it.
	holds [][]int
	// cmdr is, per attacker, whether its commander damage kills
	// (cmdrKills); nil when the crack-back does not count it.
	cmdr  []bool
	bases map[string]*crackBase
	asked map[[2]string]bool
}

// crackBase is the matchings with one attacker (or none) out of the
// swing and every home blocker in.
type crackBase struct {
	lifeUsed []bool // nil when life is not read
	lifeHeld int
	// lifeBy is the power each home blocker holds in that matching.
	lifeBy   []int
	cmdrHeld int
	cmdrUsed []bool // nil when commander damage is not read
	cmdrAny  bool   // some commander in the swing kills
}

// noneGone is the swing key with no attacker out; instance ids are
// never empty, and the key is never compared to one.
const noneGone = "\x00"

func newCrackGrid(st *state, attackers, home []*protocol.CardView) *crackGrid {
	g := &crackGrid{st: st, attackers: attackers, home: home,
		holds: make([][]int, len(attackers)), bases: map[string]*crackBase{}, asked: map[[2]string]bool{}}
	for ai, a := range attackers {
		for hi, h := range home {
			if crackBackBlocks(st, a, h) {
				g.holds[ai] = append(g.holds[ai], hi)
			}
		}
	}
	if st.crackCmdr {
		g.cmdr = make([]bool, len(attackers))
		for ai, a := range attackers {
			g.cmdr[ai] = st.cmdrKills(a)
		}
	}
	return g
}

// kills is st.crackKills(attackers less gone, home less blocker), where
// gone is the instance id of an attacker out of the swing or "" for none.
func (g *crackGrid) kills(gone, blocker string) bool {
	if gone == "" {
		gone = noneGone
	}
	key := [2]string{gone, blocker}
	if v, ok := g.asked[key]; ok {
		return v
	}
	v := g.killsNow(gone, blocker)
	g.asked[key] = v
	return v
}

func (g *crackGrid) killsNow(gone, blocker string) bool {
	st := g.st
	if g.tooFar(blocker) {
		return false
	}
	base := g.base(gone)
	if !st.myEval.CantLoseLife {
		held := base.lifeHeld
		if g.uses(base.lifeUsed, blocker) {
			held, _, _ = g.match(gone, blocker, false)
		}
		if g.swingPower(gone, false)-held >= st.myEval.Life {
			return true
		}
	}
	if g.cmdr == nil || !base.cmdrAny {
		return false
	}
	held := base.cmdrHeld
	if g.uses(base.cmdrUsed, blocker) {
		held, _, _ = g.match(gone, blocker, true)
	}
	return g.swingPower(gone, true)-held > 0
}

// tooFar reports whether no swing of the grid's kills through home less
// blocker, read off the whole swing's one matching. That matching without
// the pair blocker is in still stands, so losing blocker lets through at most
// the power it holds more; and an attacker out of the swing only lowers what
// gets through. False when a commander's damage may kill instead.
func (g *crackGrid) tooFar(blocker string) bool {
	all := g.base(noneGone)
	if all.cmdrAny {
		return false
	}
	if g.st.myEval.CantLoseLife {
		return true
	}
	through := g.swingPower(noneGone, false) - all.lifeHeld
	for hi, h := range g.home {
		if h.InstanceID == blocker {
			through += all.lifeBy[hi]
		}
	}
	return through < g.st.myEval.Life
}

// base is the matchings with gone out of the swing and all of home in.
func (g *crackGrid) base(gone string) *crackBase {
	if b := g.bases[gone]; b != nil {
		return b
	}
	b := &crackBase{}
	if !g.st.myEval.CantLoseLife {
		b.lifeHeld, b.lifeUsed, b.lifeBy = g.match(gone, "", false)
	}
	if g.cmdr != nil {
		for ai, a := range g.attackers {
			if g.cmdr[ai] && a.InstanceID != gone {
				b.cmdrAny = true
				break
			}
		}
		if b.cmdrAny {
			b.cmdrHeld, b.cmdrUsed, _ = g.match(gone, "", true)
		}
	}
	g.bases[gone] = b
	return b
}

// uses reports whether a matching's used blockers include one with the
// instance id blocker.
func (g *crackGrid) uses(used []bool, blocker string) bool {
	for hi, u := range used {
		if u && g.home[hi].InstanceID == blocker {
			return true
		}
	}
	return false
}

// swingPower is the combat power of the swing less gone, or of its
// lethal commanders only.
func (g *crackGrid) swingPower(gone string, cmdrOnly bool) int {
	n := 0
	for ai, a := range g.attackers {
		if a.InstanceID == gone || (cmdrOnly && !g.cmdr[ai]) {
			continue
		}
		n += combatPower(a)
	}
	return n
}

// match is matchBlocks' matching over the grid: the attackers less gone
// (only the lethal commanders when cmdrOnly), the home less blocker. It
// returns the power held, which home indexes hold it, and how much each does.
func (g *crackGrid) match(gone, blocker string, cmdrOnly bool) (int, []bool, []int) {
	in := make([]int, 0, len(g.attackers))
	for ai, a := range g.attackers {
		if a.InstanceID == gone || (cmdrOnly && !g.cmdr[ai]) {
			continue
		}
		in = append(in, ai)
	}
	swing := make([]*protocol.CardView, len(in))
	for i, ai := range in {
		swing[i] = g.attackers[ai]
	}
	blockerOf := make([]int, len(g.home))
	for i := range blockerOf {
		blockerOf[i] = -1
	}
	seen := make([]bool, len(g.home))
	var augment func(ai int) bool
	augment = func(ai int) bool {
		for _, hi := range g.holds[ai] {
			if seen[hi] || g.home[hi].InstanceID == blocker {
				continue
			}
			seen[hi] = true
			if blockerOf[hi] < 0 || augment(blockerOf[hi]) {
				blockerOf[hi] = ai
				return true
			}
		}
		return false
	}
	held := 0
	for _, i := range byPower(swing) {
		clear(seen)
		if augment(in[i]) {
			held += combatPower(g.attackers[in[i]])
		}
	}
	used, by := make([]bool, len(g.home)), make([]int, len(g.home))
	for hi, ai := range blockerOf {
		if ai >= 0 {
			used[hi], by[hi] = true, combatPower(g.attackers[ai])
		}
	}
	return held, used, by
}
