package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Undercity Plunder — Sorcery {1}{B} (Alchemy: Kamigawa; S82 GAP8 batch
// g062, seam S8-34, #6479):
//
//	"Target opponent discards a card. Then they may discard an additional
//	 card. If they don't, conjure a duplicate of a random card from their
//	 library into your hand. It perpetually gains prismatic."
//
// Two keyed discards in a row (PlayerDiscardsThenKeyedForEffect): the first
// is one card the opponent chooses, the second "up to one" card. "If they
// don't" is the second discarding nothing — declined, or an empty hand
// that leaves nothing to discard. Then one card of their library is picked
// on the keyed random stream and duplicated (S7-13) with prismatic (S8-34).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6c41f596-dde3-43d3-aca9-2ad0543d60cc",
		Name:         "Undercity Plunder",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
					Player: t.ID, Source: ctx.Source(), N: 1,
					Question: "Undercity Plunder — discard a card",
					Asked:    game.NewAskedItem(item),
				}, undercityPlunderMayDiscardAnother, nil)
			}
			return nil
		},
	})
}

// undercityPlunderMayDiscardAnother is "Then they may discard an additional
// card." An on-disk key.
var undercityPlunderMayDiscardAnother = game.RegisterDiscardThen("choose-cards/s82-gap8-g062-undercity-plunder-may-discard", func(g *game.Game, r game.DiscardsDone) error {
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: r.Player, Source: r.Source, N: 1, UpTo: true,
		Question: "Undercity Plunder — you may discard an additional card. If you don't, your opponent conjures a duplicate of a random card from your library",
		Asked:    game.NewAskedItem(r.Item),
	}, undercityPlunderIfTheyDont, nil)
})

// undercityPlunderIfTheyDont is "If they don't, conjure a duplicate of a
// random card from their library into your hand. It perpetually gains
// prismatic." An on-disk key.
var undercityPlunderIfTheyDont = game.RegisterDiscardThen("choose-cards/s82-gap8-g062-undercity-plunder-if-they-dont", func(g *game.Game, r game.DiscardsDone) error {
	if r.Discarded.Count() > 0 || r.Item == nil {
		return nil
	}
	return effects.ConjureRandomFromLibraryWithPrismatic(effects.NewContext(g, r.Item), r.Player, nil)
})
