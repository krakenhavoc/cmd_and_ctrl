package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tribal Forcemage — Creature — Elf Wizard {1}{G}, 1/1 (Legions, #5609):
//
//	"Morph {1}{G}
//	 When this creature is turned face up, creatures of the creature type of
//	 your choice get +2/+2 and gain trample until end of turn."
//
// The morph trigger (CR 708.8) asks for the type as it resolves, as Tribal
// Unity does; the set of creatures of that type, yours and everyone else's, is
// fixed when the answer arrives (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "245934d9-c7b7-4a97-9c56-7760d934ef27",
		Name:             "Tribal Forcemage",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Tribal Forcemage — creatures of the creature type of your choice get +2/+2 and gain trample until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Tribal Forcemage — choose a creature type",
						effects.NewContext(g, item).ItemTail(tribalForcemageTypeChosen))
					return nil
				}),
		},
	})
}

// tribalForcemageTypeChosen gives creatures of the chosen type +2/+2 and
// trample until end of turn. An on-disk key.
var tribalForcemageTypeChosen = effects.CreatureTypeChosen("then/tribal-forcemage-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	if err := (effects.BoostUntilEOT{Match: effects.OfCreatureType(t), Power: 2, Toughness: 2, Label: "Tribal Forcemage — +2/+2"}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Match: effects.OfCreatureType(t), Keywords: []string{"trample"}, Label: "Tribal Forcemage — trample"}.Apply(ctx)
})
