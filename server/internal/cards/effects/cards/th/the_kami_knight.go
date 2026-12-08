package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Kami Knight — Legendary Creature — Spirit Warrior {2}{W}, 3/3
// (Unknown Event, S82 seam S10-14, #6479):
//
//	"Other creatures you control gain all bonuses conferred by equipment
//	 attached to this creature.
//	 Creatures you control can't be goaded."
//
// Built under the owner's Q27 reading (docs/rulings/un-readings.md):
// "bonuses conferred by equipment" are the parts of an attached
// Equipment's equipped-creature effects that raise power or toughness or
// grant a keyword or an ability; restrictions and penalties are not
// bonuses. "Can't be goaded": goad effects do nothing to those creatures.
//
// The first sentence is game.StaticAbility.SharesEquipmentBonuses
// (game/shared_equipment_bonuses.go): each Equipment attached to the Knight
// lends its equipped-creature statics to the other creatures you control,
// keeping only the raises and the gained abilities. The second is the
// game.CantBeGoaded restriction on every creature you control, which the
// goad readers honour (game/goad.go).
func init() {
	const name = "The Kami Knight"
	effects.Register(effects.Spec{
		OracleID:        "192882de-ff15-4a01-abfd-fdbf01defe5b",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Other creatures you control get only the power and toughness increases and the abilities the attached Equipment gives, not its penalties or restrictions, and goad does nothing to your creatures."},
		Static: []game.StaticAbility{
			{
				Label:                  "Other creatures you control gain all bonuses conferred by equipment attached to this creature.",
				Layer:                  game.Layer6Ability,
				AppliesTo:              effects.OtherCreaturesYouControl,
				SharesEquipmentBonuses: true,
			},
			{
				Label:     "Creatures you control can't be goaded.",
				Layer:     game.Layer6Ability,
				AppliesTo: effects.CreaturesYouControl,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.ThirdRestrictions |= game.CantBeGoaded
				},
			},
		},
	})
}
