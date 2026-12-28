package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// flash_hold_same_card.go is Config.FlashHoldKeepsOtherCasts (#9887).
//
// HoldFlashCreatures (flash_hold.go) holds a flash creature's cast for the
// end step before the bot's turn. Only a cast plan-eligible is held, so a
// second cast of the same card at another price (Xeketh's granted emerge,
// which sacrifices a creature) is not, and #8268's takeSpendsFlashHold
// lets it through: takeSpendsHeld skips a take that casts the held card
// itself. In bot293's Nauctis games (seeds 2930501 and 2930503, turn 8)
// the bot held Hullbreaker Horror's plain cast in its precombat main phase
// (+9.11), then at its own beginning of combat, with the same lands open,
// cast it by emerge: off Birds of Paradise (+6.66), and off Xeketh itself
// (+3.76), its commander, which it then recast with tax.
//
// With the switch on, a take that casts the held flash card at a price
// worth less than the held cast waits with it. Where the hold lets go (the
// end step before the bot's turn, a block window) the held cast is the
// take, and a cast of the card worth more than it is taken as before.

// takeCastsHeldFlashCard reports whether take casts the card the window
// holds (moves[held], priced heldVal) for less than the held cast.
func (p *Policy) takeCastsHeldFlashCard(moves []legal.Move, take int, takeVal float64, held int, heldVal float64) bool {
	if !p.cfg.FlashHoldKeepsOtherCasts || take < 0 || held < 0 || take == held || takeVal >= heldVal {
		return false
	}
	id := castID(moves[take])
	return id != "" && id == castID(moves[held])
}
