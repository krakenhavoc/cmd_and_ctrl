package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oathkeeper, Takeno's Daisho — Legendary Artifact — Equipment {3} (Champions of
// Kamigawa, S82 OLD gap batch d115, #5603):
//
//	"Equipped creature gets +3/+1.
//	 Whenever equipped creature dies, return that card to the battlefield under
//	 your control if it's a Samurai card.
//	 When Oathkeeper is put into a graveyard from the battlefield, exile equipped
//	 creature.
//	 Equip {2}"
//
// The pump and the equip row are Amorphous Axe's. The first trigger is Skullclamp's
// "equipped creature died" condition, its body OathkeeperReturnIfSamurai. The second
// is the Equipment's own death: the equipped creature is the one it was attached to
// as it left (ExileEquippedCreatureAsItLeft).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d58b478-a64b-46e9-b62a-08c6c1ca7c13",
		Name:         "Oathkeeper, Takeno's Daisho",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(3, 1)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.EquippedCreatureDied(ev, source)
			}, "Oathkeeper, Takeno's Daisho — return that card to the battlefield under your control if it's a Samurai card", effects.OathkeeperReturnIfSamurai),
			effects.WhenThisDies("Oathkeeper, Takeno's Daisho — exile equipped creature", effects.ExileEquippedCreatureAsItLeft),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
