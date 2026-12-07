package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam8_06_helpers.go — S8-06 (#6479): mana abilities that roll a die
// or flip a coin (game/mana_random.go).

// FlipToWinColorless is "{1}: Flip a coin. If you win the flip, add {C}{C}.
// Activate only as an instant." (Mana Screw, Everythingamajig): a called
// coin, so a question, held to its controller's priority (OnlyAsAnInstant).
func FlipToWinColorless(label string) ManaAbility {
	return ManaAbility{
		Cost:      ManaAbilityCost{Mana: "{1}"},
		Label:     label,
		Condition: OnlyAsAnInstant(),
		Random: &game.ManaRandom{CallCoin: true, Faces: []game.ManaRandomFace{
			{},
			{Produced: "{C}{C}"},
		}},
	}
}
