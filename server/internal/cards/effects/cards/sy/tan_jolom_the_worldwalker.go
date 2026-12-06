package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tan Jolom, the Worldwalker — Legendary Creature — Spirit {1}{G}{W}{U}, 3/3
// (Alchemy: Ixalan; S82 GAP7 batch f191, #6479):
//
//	"At the beginning of combat on your turn, choose up to one target artifact
//	 or land you control that isn't a creature or token. Until end of turn, it
//	 becomes a 3/3 Spirit creature with vigilance and double team in addition
//	 to its other types."
//
// Up to one target, chosen as the trigger goes on the stack and checked
// again as it resolves (CR 603.3d, 608.2b). The change is one continuous
// effect from the resolving ability (CR 611.2a), pinned to the object (CR
// 400.7): Creature and Spirit are added to its types (CR 205.1a, "in
// addition to its other types"), its base power and toughness are 3/3 (layer
// 7b), and it gains vigilance and double team (layer 6), so it triggers
// double team if it attacks this turn. The land or artifact keeps its own
// abilities and types.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69bc6cdf-19f3-4c65-a422-8c7fb7350f82",
		Name:         "Tan Jolom, the Worldwalker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat("Tan Jolom, the Worldwalker — up to one target artifact or land you control that isn't a creature or token becomes a 3/3 Spirit creature with vigilance and double team until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id := effects.FirstLegalBattlefieldTarget(ctx)
					if id == uuid.Nil {
						return nil
					}
					mods := []game.Mod{game.AddTypesMod("Creature"), game.AddSubtypesMod(ctx.TextSubtypes("Spirit")...), game.AddKeywordsMod("vigilance", game.KeywordDoubleTeam)}
					return effects.ScopedEffectFor{
						Target:   id,
						Mods:     append(mods, game.SetBasePTMods(3, 3)...),
						Duration: g.UntilEndOfTurnDuration(),
						Label:    "Tan Jolom, the Worldwalker — a 3/3 Spirit creature with vigilance and double team",
					}.Apply(ctx)
				}),
				effects.TargetPermanent("up to one target artifact or land you control that isn't a creature or token",
					effects.Or(effects.Artifact(), effects.Land()), effects.YouControl(), effects.Not(effects.Creature()), effects.Not(effects.IsTokenPredicate())).WithCount(0, 1)),
		},
	})
}
