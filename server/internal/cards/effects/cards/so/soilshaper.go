package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soilshaper — Creature — Spirit {1}{G}, 1/1 (Champions of Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, target land becomes a 3/3
//	 creature until end of turn. It's still a land."
//
// The ki cycle's cast trigger (Kami of the Hunt's) with a target; the land is
// animated as Balduvian Conjurer's is, at 3/3.
func init() {
	const label = "Soilshaper — target land becomes a 3/3 creature until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "8c166a06-b056-4a05-ae23-715289e12e36",
		Name:         "Soilshaper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				land := effects.FirstLegalBattlefieldTarget(ctx)
				if land == uuid.Nil {
					return nil
				}
				return effects.BecomeCreatureUntilEOT{Target: land, Types: []string{"Creature"}, SetPower: 3, SetToughness: 3, Label: label}.Apply(ctx)
			}), effects.TargetPermanent("target land", effects.Land())),
		},
	})
}
