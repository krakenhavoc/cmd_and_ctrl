package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Bringer of the Red Beard — Legendary Creature — Human Warrior {1}{R},
// 1/1 (Unknown Event, S82 gap7 batch f262, #6479):
//
//	"When The Bringer of the Red Beard enters, create a red Equipment
//	 artifact token named Red Beard with "Equipped creature is red" and
//	 equip {1}.
//	 Red creatures you control get +1/+0.
//	 Equipped creatures you control get +1/+0."
//
// "Beard" was a false positive of the plan's clothing triage: the card needs
// no player-body seam. The token is Bling's shape with a layer 5 colour
// instead of a pump; the two anthems are Legion's Initiative's colour anthem
// and The Keeper of Four Scythes' equipped-creature anthem.
//
// No simplification.
func init() {
	equipped := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && effects.IsEquippedCreature(g, *target)
	}
	effects.Register(effects.Spec{
		OracleID:     "c6c156bc-15ae-4a99-a33d-1e7cca6ee298",
		Name:         "The Bringer of the Red Beard",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{
			effects.B16Anthem(effects.RedCreaturesYouControl, 1, 0),
			effects.B16Anthem(equipped, 1, 0),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Bringer of the Red Beard — create the Red Beard token",
				effects.Do(effects.CreateToken{Template: effects.RedBeardEquipmentToken(), N: 1})),
		},
	})
}
