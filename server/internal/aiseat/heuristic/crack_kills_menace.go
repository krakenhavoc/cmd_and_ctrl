package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_kills_menace.go is Config.CrackKillsMenacePairs (#8707).
//
// crackSwingOf decides whether one opponent's swing kills the bot from
// crackUnblocked, which counts every menace attacker as unblockable,
// however many creatures the bot has at home. deadAnywayAttack (#6724,
// #6791) reads that kill. In seed 22300403, round 9, a seat on 15 with
// five untapped creatures and 16 commander damage from Satya,
// Aetherflux Genius (5/7 menace) read Satya as connecting for 21, sent
// all five "dead anyway" at a seat on 9, left it on 6 and died to the
// crack-back. Any two of the five could block Satya (CR 702.111b).
//
// With the switch on, a swing that kills by crackUnblocked's read is
// read again with menace attackers stopped by two blockers each: every
// choice of which menace attackers the bot pairs off is tried (up to
// menacePairLimit of them), each pair matched first, then the others
// one blocker each by crackUnblocked's rules, the biggest by weight
// first. The swing kills only if every choice still kills, and the one
// it keeps is the least damaging choice that leaves the bot alive. A
// menace attacker with trample stays unblockable, as before. Only the
// kill check reads this. The crack-back's expected damage (eq) is
// unchanged.

// menacePairLimit bounds the subsets tried: 2^6 matchings at most.
const menacePairLimit = 6

// menacePairedSwing is s, the swing crackUnblocked's read says kills
// the bot, read again with two blockers able to stop a menace attacker.
// It returns the least damaging read that leaves the bot alive, or s
// when every read still kills.
func (p *Policy) menacePairedSwing(st *state, theirs, home []*protocol.CardView, weight func(*protocol.CardView) float64, s crackSwing, life, budget int, cantLose bool) crackSwing {
	if !p.cfg.CrackKillsMenacePairs || len(home) < 2 {
		return s
	}
	var menace, rest []*protocol.CardView
	for _, a := range theirs {
		if hasKeyword(a, "menace") && !hasKeyword(a, "trample") {
			menace = append(menace, a)
		} else {
			rest = append(rest, a)
		}
	}
	if len(menace) == 0 || len(menace) > menacePairLimit {
		return s
	}
	sort.SliceStable(rest, func(i, j int) bool { return weight(rest[i]) > weight(rest[j]) })
	best, found := s, false
	for mask := 1; mask < 1<<len(menace); mask++ {
		unblocked, ok := menacePairs(st, menace, rest, home, mask)
		if !ok {
			continue
		}
		t := p.crackTally(st, unblocked, cantLose)
		if t.kills(life, budget, cantLose) {
			continue
		}
		if !found || t.lost+t.poison < best.lost+best.poison {
			best, found = t, true
		}
	}
	if !found {
		return s
	}
	return best
}

// menacePairs blocks the menace attackers mask picks with two blockers
// each, then rest (in weight order) with one each as crackUnblocked
// does. ok is false when the picked pairs can't all be found. The
// result is what gets through: the menace attackers not picked and
// whatever of rest no blocker is left for.
func menacePairs(st *state, menace, rest, home []*protocol.CardView, mask int) (unblocked []*protocol.CardView, ok bool) {
	blockerOf := make([]int, len(home))
	for i := range blockerOf {
		blockerOf[i] = -1
	}
	// Slots: two for each picked menace attacker, then one for each of
	// rest. A slot once matched stays matched as later slots augment.
	var edges [][]int
	augment := func(slot int) bool {
		var try func(int, []bool) bool
		try = func(sl int, seen []bool) bool {
			for _, bi := range edges[sl] {
				if seen[bi] {
					continue
				}
				seen[bi] = true
				if blockerOf[bi] < 0 || try(blockerOf[bi], seen) {
					blockerOf[bi] = sl
					return true
				}
			}
			return false
		}
		return try(slot, make([]bool, len(home)))
	}
	for mi, a := range menace {
		if mask&(1<<mi) == 0 {
			unblocked = append(unblocked, a)
			continue
		}
		var e []int
		for bi, b := range home {
			if couldBlock(st, st.me, a, b) {
				e = append(e, bi)
			}
		}
		for range 2 {
			edges = append(edges, e)
			if !augment(len(edges) - 1) {
				return nil, false
			}
		}
	}
	for _, a := range rest {
		var e []int
		for bi, b := range home {
			if !couldBlock(st, st.me, a, b) {
				continue
			}
			if hasKeyword(a, "trample") && (hasKeyword(a, "deathtouch") || effectiveToughness(b) < combatPower(a)) {
				continue
			}
			e = append(e, bi)
		}
		edges = append(edges, e)
		if !augment(len(edges) - 1) {
			unblocked = append(unblocked, a)
		}
	}
	return unblocked, true
}
