package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// held_wipe_hold.go is #10228: an untargeted held removal keeps its mana
// in the bot's own main phase.
//
// hold_removal.go sets instant removal aside for an opponent's turn, and
// with Config.HoldRemovalMana holdCards (holdup.go) makes it a hold card
// at holdRemovalShare of its price, so holdUp weighs the turn's line
// against keeping that mana open. That was done only for a cast with a
// target pick (removalHoldPick, removalHoldPicks): an instant wipe has
// none, so it made no hold card, holdUp kept every decision, and any
// take over the bar spent the wipe's mana. #7084's takeSpendsHeld guards
// the same mana, but only at instant speed. In judged149's Two-Headed
// Giant seed 14910802 (turn 6, seq 637) blc-animated-army held Starstorm
// for X=4 (+13.84), which killed all six of the opponents' creatures,
// equipped Basilisk Collar for {2} (+0.90), and cast Starstorm for X=2
// (+2.09) that combat: two of the six died, and the team lost the next
// round.
//
// So a held cast that targets nothing is a hold card too, at its best
// cast's share (holdCards keeps the best-priced cast of a card, so of an
// X wipe the best-priced X). A targeted removal is unchanged: it is held
// at its pick as before, or makes no hold card where it made none.

// untargetedRemovalHold reports whether the held removal cast cp of card
// targets nothing, so holdCards holds it without a pick.
func untargetedRemovalHold(card *protocol.CardView, cp castParams) bool {
	return card != nil && len(spellTargets(card, cp)) == 0
}

// heldWipeCard is the hold card of a held untargeted removal cast priced v
// and costing cost.
func heldWipeCard(card *protocol.CardView, cost manaCost, v float64) holdCard {
	share := holdRemovalShare * v
	return holdCard{card: card, cost: cost, kind: holdSure, value: share, edgeless: share, chance: 1, wipe: true}
}
