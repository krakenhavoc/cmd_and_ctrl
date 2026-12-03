package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Berserker — Legendary Creature — Tiefling Barbarian {1}{R}{R},
// 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, target creature an opponent
//	 controls can't block this turn."
//
// The first trigger watches the specialization from a graveyard and gives the
// returned card the can't-block bundle perpetually (S7-04); the second
// watches it from every zone it could have been in (CR 113.6). The target creature an opponent controls can't block until end of turn if it is still legal as the trigger resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3c6f7139-f09b-42fa-add0-1f6f53b7e61f",
		Name:            "Karlach, Tiefling Berserker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7KarlachReturn("Karlach, Tiefling Berserker"),
			effects.Gap7KarlachFromAnyZone(effects.Targeting(
				effects.WhenThisSpecializes("Karlach, Tiefling Berserker — target creature an opponent controls can't block this turn", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id := effects.FirstLegalBattlefieldTarget(ctx)
					if id == uuid.Nil {
						return nil
					}
					return effects.RestrictUntilEOT{Target: id, Restrictions: game.CantBlock, Label: "Karlach, Tiefling Berserker — can't block"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))),
		},
	})
}
