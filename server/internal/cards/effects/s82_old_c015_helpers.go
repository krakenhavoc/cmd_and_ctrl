package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_c015_helpers.go — shared pieces of S82 gap batch c015 (#5557).

// OldC015BoostTargetAndSameName is "Target creature and all other creatures
// with the same name as that creature get +P/+T until end of turn" (Echoing
// Courage) as a spell's OnResolve. The target is a real target; the others are
// not. The set is the target plus every other creature sharing its post-layer
// name as the spell resolves (CR 611.2c); a creature that enters later is not
// boosted. With the target illegal the spell does nothing (CR 608.2b).
func OldC015BoostTargetAndSameName(power, toughness int, label string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		ctx = ctx.AsGroupMember()
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			for _, id := range S82RprB17SameNameAsTarget(ctx.Game, t.ID) {
				c, ok := ctx.Game.LookupCardForEffect(id)
				if !ok || !c.IsCreature() {
					continue
				}
				if err := (BoostUntilEOT{Target: id, Power: power, Toughness: toughness, Label: label}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		}
		return nil
	}
}
