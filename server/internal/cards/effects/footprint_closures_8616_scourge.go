package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8616_scourge.go — Scourge of Fleets' entry as a Do
// step that declares its footprint (#8616), so Salinae's token copy of it
// folds into Salinae's item and a batch with Arixmethes' slumber counter
// no longer asks for an order. It does what the closure it replaces did.

// BounceOpponentsCreaturesByIslands is "return each creature your
// opponents control with toughness X or less to its owner's hand, where X
// is the number of Islands you control" (Scourge of Fleets). X is counted
// as it resolves, through the layers and the source's text (a nonbasic
// Island counts), and every creature it reaches returns in one event;
// tokens cease to exist.
type BounceOpponentsCreaturesByIslands struct{}

func (BounceOpponentsCreaturesByIslands) Apply(ctx *Context) error {
	ctx.Game.RecomputeLayersIfStaleLocked()
	island := ctx.TextSubtype("Island")
	x := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsLand() && c.HasSubtype(island) {
			x++
		}
	}
	return BounceAllMatching{
		Match: func(g *game.Game, caster uuid.UUID, c game.Card) bool {
			return g.IsOpponent(caster, c.Controller) && c.IsCreature() && c.CurrentToughness() <= x
		},
	}.Apply(ctx)
}

func (BounceOpponentsCreaturesByIslands) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintBounceOpponentsCreaturesByIslands}, true
}
