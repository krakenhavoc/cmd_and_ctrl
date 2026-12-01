package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam_total_power_tap_cost_helpers.go — the S82 total-power tap cost
// (#5458).

// TapOtherCreaturesWithTotalPower is the cost "Tap any number of untapped
// creatures you control other than this creature with total power N or
// greater" (Mossbridge Troll): saddle's walk without the keyword
// (game.AbilityCost.TapPower). The creatures are named on the activation's
// crew_ids, and nothing crews or saddles anything.
func TapOtherCreaturesWithTotalPower(n int) game.AbilityCost {
	return game.AbilityCost{TapPower: n}
}
