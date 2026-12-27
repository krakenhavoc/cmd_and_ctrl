package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Peer Pressure — Sorcery {3}{U} (Onslaught, S82 gap batch d048, #5610):
//
//	"Choose a creature type. If you control more creatures of that type than each other
//	 player, you gain control of all creatures of that type. (This effect lasts
//	 indefinitely.)"
//
// The type is chosen as the spell resolves (CR 608.2d). Then, counted through the
// layered view (a changeling is every type): if you control strictly more creatures of
// that type than every other player still in the game, you gain control of every
// creature of that type on the battlefield, indefinitely (CR 611.2a), each pinned to the
// object it is now (CR 400.7). A tie, or fewer than anyone, changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd6b02f9-277e-4f6a-b0a4-d893a939cf73",
		Name:         "Peer Pressure",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseCreatureTypeTail(ctx.Game, ctx.Controller(), ctx.Source(),
				"Peer Pressure — choose a creature type", ctx.ItemTail(peerPressureTypeChosen))
			return nil
		},
	})
}

// peerPressureTypeChosen is the rest of the spell once the type is known. An on-disk
// key: never renamed, never reused.
var peerPressureTypeChosen = effects.CreatureTypeChosen("then/old-d048-peer-pressure-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	g := ctx.Game
	g.RecomputeLayersIfStaleLocked()
	counts := map[uuid.UUID]int{}
	var all []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.HasSubtype(t) {
			counts[c.Controller]++
			all = append(all, c.InstanceID)
		}
	}
	mine := counts[ctx.Controller()]
	for _, p := range ctx.OtherPlayers() {
		if counts[p] >= mine {
			return nil
		}
	}
	for _, id := range all {
		if err := (effects.GainControl{Target: id, Duration: g.PinnedTo(game.IndefiniteDuration(), id),
			Label: "Peer Pressure — gain control of the " + t + " creatures"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
