package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// keep_overload.go is #8438's Config.KeepOverloadAnswers: a card whose
// overload is a sweep keeps its single-target mode for a real threat on
// its own, not on a share of keep_answers.go's bar.
//
// KeepAnswers (#6626, #8227) keeps a removal card while its pick is priced
// below KeepAnswerThreat divided among the answers in hand: two answers
// keep each other cheap, since either takes the next threat. A card whose
// overload declares a sweep (Cyclonic Rift, Vandalblast, Damn) is not one
// of two interchangeable answers: nothing else in hand does what its
// overload does. In bot165's games a Path to Exile, an Infernal Grasp and
// an Utter End beside Cyclonic Rift cut its bar to 1.0, and the Rift went
// at a Sol Ring on turn 2 (seed 165101, atraxa-superfriends); Pongify
// beside Vandalblast let it take a Palladium Myr on turn 2 (165101,
// izzet-spellslinger).
//
// With the switch on, such a cast counts as the only answer in hand: its
// pick has to be worth KeepAnswerThreat. The overload cast itself names
// its cost and is not this test's. Everything else in keepsAnswer (a
// damage pick, the pick that opens this turn's attack, an opponent's item
// on the stack, no opponent holding a card) is unchanged. Off
// (BaselineConfig and `heuristic-without:KeepOverloadAnswers`) the bar is
// shared as before.

// forgoesSweep reports whether cast cp of card leaves unpaid an
// alternative cost of card whose purpose declares a sweep: the
// single-target mode of an overload card.
func forgoesSweep(card *protocol.CardView, cp castParams) bool {
	if card == nil {
		return false
	}
	for i := range card.AlternativeCosts {
		ac := &card.AlternativeCosts[i]
		if ac.Key != cp.AlternativeCost && ac.Purpose != nil && ac.Purpose.Sweep != nil {
			return true
		}
	}
	return false
}
