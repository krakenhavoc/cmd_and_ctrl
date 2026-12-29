package heuristic

import (
	"slices"
	"sort"
)

// lethal_free_pick.go — Config.KillPicksBestTarget (bot321's removal-target
// audit).
//
// killPieces keeps at most lethalMaxOptions moves of each card, the ones
// that reach furthest toward a kill, and among equal reach the first in
// the move list. When a card's target does not change the kill (a cast
// that is in the line for the cast trigger it pays, or removal at a
// creature that blocks nobody the line attacks), every target reaches
// equally far, so the kept four are whichever the enumerator offered
// first. Seed 3211100 (curated table 1, round 12): esper-control's line
// was "Mortify, then Ambition's Cost kills heuristic0", the casts paying
// Y'shtola's drain. Nineteen Plant tokens came before Avenger of Zendikar
// in the move list, so Mortify went at a Plant (5.10) with the Avenger
// (144.14) on offer, and the Avenger's controller won the game.
//
// The line's first piece is the only card cast in this window (the next
// window searches again), so once a line is found its first piece is
// moved to the card's best-priced move that still makes the same kill:
// the same seats killed, the same seat, the cards alone still killing
// when they did, and no less damage to spare (a mode that trades Boros
// Charm's 4 to the face for double strike keeps the burn).
//
// The kill search's other lines are not re-searched: only the target of
// the card the window casts changes.

// bestFreePick is line with its first piece moved to the card's
// best-priced option that kills as much. kills prices a line with its
// mana, as searchKill does.
func (p *Policy) bestFreePick(st *state, line lethalPlan, kills func([]*killPiece) (lethalPlan, bool)) lethalPlan {
	if !p.cfg.KillPicksBestTarget || len(line.pieces) == 0 {
		return line
	}
	first := line.pieces[0]
	if len(first.siblings) < 2 {
		return line
	}
	alts := make([]*killPiece, 0, len(first.siblings))
	for _, k := range first.siblings {
		if k == first || k.index == first.index {
			continue
		}
		k.value, _ = p.valueOf(st, k.move)
		if k.value > first.value+HeldPickMargin {
			alts = append(alts, k)
		}
	}
	sort.SliceStable(alts, func(i, j int) bool { return alts[i].value > alts[j].value })
	for _, k := range alts {
		swapped := slices.Clone(line.pieces)
		swapped[0] = k
		ordered := orderLine(swapped)
		if ordered[0] != k {
			continue
		}
		got, ok := kills(ordered)
		if !ok || got.kills < line.kills || got.target != line.target || (line.cards && !got.cards) || got.margin < line.margin {
			continue
		}
		got.pieces = ordered
		return got
	}
	return line
}
