package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// flash_hold_take.go is Config.TakeKeepsFlashMana (#8268).
//
// HoldFlashCreatures (flash_hold.go) keeps a flash creature for the end
// step before the bot's turn, and #7084's takeSpendsHeld keeps held
// removal's mana from a take at instant speed. It left the flash card
// out on the premise that "the next window still makes" its cast. That
// holds only while its mana stays: no land untaps between the bot's own
// combat and that end step. In judged79's seed 7979207 the bot held
// Ancient Stone Idol (+16.12, {10}) with ten lands, then at begin combat
// activated Cemetery Reaper ({2}{B}, +6.10 and +4.65) or Phyrexian
// Reclamation, and spent the rest in its second main phase. The Idol was
// offered 45 times and never cast (judged-4c1ca250-2147-s2,
// judged-4c1ca250-2505-s2). With the switch on, in the bot's own turn
// such a take waits as it does for held removal: when it would leave the
// held card uncastable and holdRemovalShare of the held card's price is
// worth more than it. On an opponent's turn the take stands: an end-step
// wipe (counted-sweep-1d55e848-1303-s3, counted-sweep-5b90cd0c-1019-s1)
// is worth casting there even when the flash creature then waits a
// round, which is why #7084 left the flash card out.

// takeSpendsFlashHold reports whether take leaves the flash card this
// window holds (moves[held], priced heldVal) uncastable when the hold is
// worth more.
func (p *Policy) takeSpendsFlashHold(st *state, moves []legal.Move, take int, takeVal float64, held int, heldVal float64) bool {
	if !p.cfg.TakeKeepsFlashMana || held < 0 || !st.myTurn {
		return false
	}
	return p.takeSpendsHeld(st, moves, take, takeVal, []int{held}, []float64{heldVal})
}
