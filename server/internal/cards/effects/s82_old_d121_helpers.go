package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d121_helpers.go — shared pieces of S82 OLD gap batch d121 (#5603).

// DealtDamageBySource narrows a player clause to "target player dealt damage
// by this [source] this turn", combat or not (Wicked Akuba,
// game.TargetSpec.DealtDamageBySource).
func DealtDamageBySource(spec *game.TargetSpec) *game.TargetSpec {
	spec.DealtDamageBySource = true
	return spec
}

// TargetPlayerLosesOneLife is the resolution of "Target player loses 1 life"
// for an ability whose one target is a player (Wicked Akuba). Life loss, not
// damage.
func TargetPlayerLosesOneLife(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return GainLife{Player: t.ID, Amount: -1}.Apply(ctx)
		}
	}
	return nil
}
