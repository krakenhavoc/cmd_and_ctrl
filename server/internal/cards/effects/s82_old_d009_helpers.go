package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d009_helpers.go — Odyssey, gap batch d009 (#5613).

// OldD009GainTwoPerCardInYourGraveyard is Ancestral Tribute's "You gain 2 life
// for each card in your graveyard", counted as the spell resolves. The spell is
// on the stack, not in the graveyard, while it does (CR 608.2n).
func OldD009GainTwoPerCardInYourGraveyard(item *game.StackItem, ctx *Context) error {
	return GainLife{Amount: 2 * B31GraveyardSize(ctx.Game, item.Controller)}.Apply(ctx)
}

// OldD009AetherBurstCount is "X, where X is one plus the number of cards named
// Aether Burst in all graveyards as you cast this spell": read once as the
// spell is announced (CR 601.2b), while it is on the stack and so in no
// graveyard. It answers a target count (TargetSpec.MaxFrom).
var OldD009AetherBurstCount = game.RegisterDivideAmount("s82-old-d009/aether-burst-count",
	func(g *game.Game, _ game.DivideAmountArgs) game.DivideSpec {
		n := 1
		for _, p := range g.Seats {
			if p == nil || p.Graveyard == nil {
				continue
			}
			for _, c := range p.Graveyard.Cards {
				if c.Name == "Aether Burst" {
					n++
				}
			}
		}
		return game.DivideSpec{Total: n}
	})

// OldD009TapAllCreaturesWithoutFlying is "Tap all creatures without flying."
func OldD009TapAllCreaturesWithoutFlying(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, And(Creature(), WithoutKeyword("flying"))) {
		ids = append(ids, c.InstanceID)
	}
	return TapEach(ctx, ids)
}
