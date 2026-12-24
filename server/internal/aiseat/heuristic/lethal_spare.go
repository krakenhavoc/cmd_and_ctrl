package heuristic

import "slices"

// lethal_spare.go is #7631's Config.KillKeepsSpareInstants: an instant the
// kill does not need stays in hand.
//
// Among the lines that kill (lethal_search.go), betterLine takes the one
// with the most damage to spare. That is right between two ways to spend
// the same cards, but it also added cards the kill never needed. In
// judged-e96a7ee1-1370-s0 Akroma's Will alone made Aurelia's 16 flying
// damage lethal into a seat at 14, and the bot began with Boros Charm's 4
// at that seat's face, for "12 to spare".
//
// An instant in hand is that margin already: if a blocker or a removal
// spell cuts the attack short, the bot can still cast it, with the mana
// the line leaves open. So once the line is chosen, each instant whose
// absence still leaves as many seats dead is dropped from it, the last
// cast first. A sorcery, a creature or any other piece has no such later
// window during combat and stays, as before.

// withoutSpareInstants is the kill line with the instants it does not need
// taken out. kills prices a line with its mana, as searchKill does.
func (p *Policy) withoutSpareInstants(line lethalPlan, kills func([]*killPiece) (lethalPlan, bool)) lethalPlan {
	if !p.cfg.KillKeepsSpareInstants {
		return line
	}
	for i := len(line.pieces) - 1; i >= 0 && len(line.pieces) > 1; i-- {
		if !isType(line.pieces[i].card, "instant") {
			continue
		}
		rest := slices.Delete(slices.Clone(line.pieces), i, i+1)
		if fewer, ok := kills(rest); ok && fewer.kills >= line.kills {
			fewer.pieces = rest
			line = fewer
		}
	}
	return line
}
