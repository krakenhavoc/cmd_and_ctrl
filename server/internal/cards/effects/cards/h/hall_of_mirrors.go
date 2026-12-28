package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hall of Mirrors — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Choose target creature you control. Each other creature you
//	 control becomes a copy of that creature until end of turn, except it isn't
//	 legendary."
//
// Mirrorweave's shape: the target's copiable values are read as the visit
// resolves (CR 707.2) and each other creature the controller controls then
// becomes that copy until end of turn, minus the legendary supertype (CR
// 707.9a). The set of "each other creature you control" is fixed as the effect
// begins (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "327b89dd-2ec5-4498-9ddb-c097851e69a3",
		Name:         "Hall of Mirrors",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Hall of Mirrors", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				model, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				var others []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsCreature() && c.Controller == item.Controller && c.InstanceID != model {
						others = append(others, c.InstanceID)
					}
				}
				return effects.BecomeCopy{
					Targets: others,
					Of:      model,
					Except:  func(v *game.PrintedValues) { v.RemoveSupertype("Legendary") },
					Label:   "Hall of Mirrors — becomes a copy of the chosen creature until end of turn, except it isn't legendary",
				}.Apply(ctx.AsGroupMember())
			}), effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
