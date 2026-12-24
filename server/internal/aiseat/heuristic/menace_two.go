package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// menace_two.go is Config.MenaceNeedsTwo (#6724): in the kill count a
// menace attacker takes two of the defender's blockers.
//
// matchBlocks lets one blocker stop a menace attacker whenever two could
// block it, though a legal block needs both (CR 702.111b). So four
// blockers were counted as stopping four menace Rabbits, not two, and
// judged-6f25a146-1963-s3's swing at a seat on 7 fell short by one.
//
// Finding the defender's best blocks exactly is harder with pairs, so
// this is a bound that never overcounts the damage. Each menace attacker
// becomes two halves of half its power, and one blocker stops one half.
// Every legal block is a matching of the halves that stops as much, so
// the best matching stops at least what the defender's best blocks do,
// and what it lets through is no more than what really connects.

// menaceThrough is the damage attackers connect for with each menace
// attacker needing two blockers, or 0 when none has menace.
func menaceThrough(attackers, blockers []*protocol.CardView, can func(a, b *protocol.CardView) bool) int {
	halves := make([]*protocol.CardView, 0, len(attackers)+4)
	// of is each half's real attacker, nil when too few blockers could
	// block it.
	of := make(map[*protocol.CardView]*protocol.CardView, len(attackers)+4)
	menace := false
	for _, a := range attackers {
		n, real := 1, a
		if hasKeyword(a, "menace") {
			menace = true
			n = 2
			eligible := 0
			for _, b := range blockers {
				if can(a, b) {
					eligible++
				}
			}
			if eligible < 2 {
				real = nil
			}
		}
		for range n {
			h := *a
			// Doubled, so that half a menace attacker's power is whole.
			h.Power = 2 * combatPower(a) / n
			halves = append(halves, &h)
			of[&h] = real
		}
	}
	if !menace {
		return 0
	}
	through, _ := matchBlocks(false, halves, blockers, func(a, b *protocol.CardView) bool {
		return of[a] != nil && can(of[a], b)
	})
	return (through + 1) / 2
}
