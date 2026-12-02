package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashen-Skin Zubera — Creature — Zubera Spirit {1}{B}, 1/2 (Champions of
// Kamigawa, S82 #5603):
//
//	"When this creature dies, target opponent discards a card for each Zubera
//	 that died this turn."
//
// The count is the turn's Zubera deaths (ZuberaThatDiedThisTurn), read as the
// trigger resolves and including this one, since its own move is in the log;
// each Zubera that dies triggers its own copy of the ability, so two of them
// dying together discard for two each.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af9dc302-0345-402f-8e6b-e9706da14bca",
		Name:         "Ashen-Skin Zubera",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Ashen-Skin Zubera — target opponent discards a card for each Zubera that died this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetPlayer {
							continue
						}
						return effects.DiscardCards{Player: t.ID, N: effects.ZuberaThatDiedThisTurn(g, item)}.Apply(ctx)
					}
					return nil
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
