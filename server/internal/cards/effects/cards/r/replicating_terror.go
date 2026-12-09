package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Replicating Terror — Instant {1}{B} (set ydsk, Alchemy: Duskmourn; S82 GAP7
// batch f184, #6479):
//
//	"Each opponent sacrifices a nontoken creature. For each creature
//	 sacrificed this way, conjure a duplicate of it into your graveyard."
//
// An edict (Momentum Breaker's shape): every opponent chooses a nontoken
// creature they control, all are sacrificed together, and the keyed "then" is
// told what really left. Each sacrificed creature's card gets a duplicate
// (S7-13: the card's own printed characteristics and perpetual changes, none of
// its counters or copy effects), conjured into the caster's graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87922216-84c0-4d34-babc-10fed82ed2d3",
		Name:         "Replicating Terror",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.EachPlayerSacrifices{
				ExceptController: true,
				Match:            effects.And(effects.Creature(), effects.Not(effects.IsTokenPredicate())),
				Label:            "a nontoken creature",
				Keyed:            replicatingTerrorSacrificed,
			}.Apply(ctx)
		},
	})
}

// replicatingTerrorSacrificed is "for each creature sacrificed this way,
// conjure a duplicate of it into your graveyard". An on-disk key.
var replicatingTerrorSacrificed = effects.RegisterEdictThen("prompt-run/s82-gap7-f184-replicating-terror", func(ctx *effects.Context, sacrificed game.PromptedSacrifices) error {
	ids := sacrificed.Cards()
	if len(ids) == 0 {
		return nil
	}
	_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneGraveyard, game.KeyedTail{}, ids...)
	return err
})
