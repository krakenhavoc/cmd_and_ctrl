package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// TargetPlayerLosesYouGain is "target <player> loses N life and you gain
// N life" as a declared step (Vein Ripper, Vengeful Bloodwitch, Cabal
// Archon, #8719): TargetOpponentLosesAndYouGain's resolution, the first
// still-legal player target losing N and then the item's controller
// gaining N, only when a target was drained. A lone target that is gone
// has already countered the ability (CR 608.2b), so the gain can't happen
// without the loss. Its footprint is the two steps Blood Artist's body
// declares: a targeted loss and the controller's gain.
type TargetPlayerLosesYouGain struct {
	N int
}

func (s TargetPlayerLosesYouGain) Apply(ctx *Context) error {
	if s.N <= 0 || ctx.Item == nil {
		return nil
	}
	return TargetOpponentLosesAndYouGain(ctx.Game, ctx.Item, s.N)
}

func (s TargetPlayerLosesYouGain) footprints() ([]game.FootprintStep, bool) {
	if s.N <= 0 {
		return nil, false
	}
	lose, _ := TargetPlayerLosesLife(s).Footprint()
	gain, _ := GainLife{Amount: s.N}.Footprint()
	return []game.FootprintStep{lose, gain}, true
}
