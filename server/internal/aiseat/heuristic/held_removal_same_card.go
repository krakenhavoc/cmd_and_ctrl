package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// held_removal_same_card.go is Config.HeldRemovalKeepsOtherCasts (#10111).
//
// HoldRemoval (hold_removal.go) sets instant removal aside for an
// opponent's turn. Only the removal casts are held, so a cast of the same
// card at its other face is ranked as an ordinary take, and
// takeSpendsHeld (#7084) skips a take that casts the held card itself. In
// judged137's seed 13710400, turn 4, the bot held Swift End at Atraxa,
// Praetors' Voice (+4.20) and in the same main phase cast Murderous Rider
// as a creature (+3.25): the adventure was gone, and Atraxa, soon under
// Lightning Greaves, killed the seat on turn 7. #9887
// (flash_hold_same_card.go) closed the same gap for a held flash creature.
//
// With the switch on, a take that casts another face of a card the window
// holds as removal (an adventure's creature, an MDFC's other face, a split
// card's other half), worth less than a held cast of the card, waits with
// it. The same face at another target is not stopped: that is the hold's
// own release (an attacker in combat with the bot, hold_removal.go) and
// KeepBestPick's (held_pick.go). Where the hold lets go the held cast is
// ranked as any other, and a cast of the card worth more than it is taken
// as before.

// takeCastsHeldRemovalCard reports whether take casts, at another face, a
// card one of the window's held removal casts (moves[held[k]], priced
// vals[k]) casts, for less than that held cast.
func (p *Policy) takeCastsHeldRemovalCard(moves []legal.Move, take int, takeVal float64, held []int, vals []float64) bool {
	if !p.cfg.HeldRemovalKeepsOtherCasts || take < 0 {
		return false
	}
	id := castID(moves[take])
	if id == "" {
		return false
	}
	face := castFace(moves[take])
	for k, h := range held {
		if h != take && vals[k] > takeVal && castID(moves[h]) == id && castFace(moves[h]) != face {
			return true
		}
	}
	return false
}

// castFace is the face and fuse a cast move casts: two casts of one card
// with the same castFace are the same spell, perhaps at other targets or
// costs.
func castFace(m legal.Move) [2]int {
	cp := decode[castParams](m.Params)
	fuse := 0
	if cp.Fuse {
		fuse = 1
	}
	return [2]int{cp.Face, fuse}
}
