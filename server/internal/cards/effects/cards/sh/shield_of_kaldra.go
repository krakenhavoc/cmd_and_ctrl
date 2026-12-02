package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shield of Kaldra — Legendary Artifact — Equipment {4} (Darksteel, S82 OLD gap
// batch d067, #5605):
//
//	"Equipment named Sword of Kaldra, Shield of Kaldra, and Helm of Kaldra have
//	 indestructible.
//	 Equipped creature has indestructible.
//	 Equip {4}"
//
// Darksteel Plate's grant to the equipped creature, and a layer-6 static over every
// Equipment on the battlefield whose name is one of the three (the Shield's own
// included, whoever controls it): the keyword is added once however many
// of the three are out, and a permanent that stops being named so loses it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4fdd570f-dbe0-486f-9843-f77f80956307",
		Name:         "Shield of Kaldra",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label: "Equipment named Sword of Kaldra, Shield of Kaldra, and Helm of Kaldra have indestructible.",
				Layer: game.Layer6Ability,
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
					return target.HasSubtype("Equipment") && effects.OldD067IsAKaldraName(target.Name)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, "indestructible")
				},
			},
			effects.GrantToAttached("indestructible"),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{4}")},
	})
}
