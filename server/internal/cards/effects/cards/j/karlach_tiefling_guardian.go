package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Guardian — Legendary Creature — Tiefling Barbarian {1}{R}{G},
// 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, another target creature you
//	 control gets +4/+4 until end of turn."
//
// The first trigger watches the specialization from a graveyard and gives the
// returned card the can't-block bundle perpetually (S7-04); the second
// watches it from every zone it could have been in (CR 113.6). The other creature gets +4/+4 until end of turn if it is still legal as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8dc48c0b-6531-482f-be80-d1101922a7c1",
		Name:            "Karlach, Tiefling Guardian",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7KarlachReturn("Karlach, Tiefling Guardian"),
			effects.Gap7KarlachFromAnyZone(effects.Targeting(
				effects.WhenThisSpecializes("Karlach, Tiefling Guardian — another target creature you control gets +4/+4 until end of turn", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id := effects.FirstLegalBattlefieldTarget(ctx)
					if id == uuid.Nil {
						return nil
					}
					return effects.BoostUntilEOT{Target: id, Power: 4, Toughness: 4, Label: "Karlach, Tiefling Guardian — +4/+4"}.Apply(ctx)
				}),
				effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl())))),
		},
	})
}
