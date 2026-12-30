package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// lookahead_best_pick.go is Config.LookaheadReadsBestPick (#10203): with
// the lookahead on (`heuristic-lookahead`), a cast that atBestPick will
// move to its card's best held pick is forecast at that pick.
//
// A removal card held for a better target (noteHeldPicks) is weighed in
// the plan at a weaker one, and atBestPick moves the cast to the held
// pick once the plan is chosen (held_pick.go). The forecast read the
// weaker target's outlook instead. In judged141's window
// (judged-ebcc847c-1763-s2, #10160), on 8 life against an 8/8 flying
// Wan Shi Tong, the plan's Assassin's Trophy line named a tapped
// Dragonlord Ojutai. The forecast saw the Ojutai gone and Wan Shi Tong's
// lethal swing still coming, marked the line down by 4.71, and the
// plan dropped the Trophy for Atraxa and Lightning Greaves. The cast it
// stood for removes Wan Shi Tong and stops that swing.

// lookaheadMove is the move the forecast reads for cast moves[i], priced
// v: the card's best held pick when atBestPick would move the cast
// there, else moves[i] itself.
func (p *Policy) lookaheadMove(st *state, moves []legal.Move, i int, v float64) legal.Move {
	if !p.cfg.LookaheadReadsBestPick {
		return moves[i]
	}
	j, ok := p.bestPickOf(st, moves[i], v)
	if !ok || j < 0 || j >= len(moves) || j == i {
		return moves[i]
	}
	// The same exceptions atBestPick makes: the pick that can be
	// targeted only now (#10007), and the fog's mana (#8197).
	if p.untapHexproofLosesWindow(st, moves[i]) && !p.heldPickKillsAlone(st, moves[j]) {
		return moves[i]
	}
	if p.redirectStrandsShield(st, moves, i, j) {
		return moves[i]
	}
	return moves[j]
}
