package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Keeper of Four Scythes — Legendary Creature — Human Wizard {3}{W}{W},
// 1/1 (Unknown Event, S82 gap7 batch f075, #6479):
//
//	"Echo {3}{W}{W}
//	 When The Keeper of Four Scythes enters, create four Scythe tokens.
//	 (They're Equipment with "Equipped creature gets +1/+1" and equip {2}.)
//	 Equipped creatures you control get +1/+1."
//
// Echo is Mogg War Marshal's. The static is Stone Haven Outfitter's anthem
// over equipped creatures its controller controls, in addition to the +1/+1
// each Scythe gives.
//
// No simplification.
func init() {
	equipped := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && effects.IsEquippedCreature(g, *target)
	}
	effects.Register(effects.Spec{
		OracleID:     "72020878-cc20-4cc4-8a74-225203e6a9df",
		Name:         "The Keeper of Four Scythes",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 4},
		Static:       []game.StaticAbility{effects.B16Anthem(equipped, 1, 1)},
		Triggered: []game.TriggeredAbility{
			effects.Echo("The Keeper of Four Scythes", "{3}{W}{W}"),
			effects.WhenThisEnters("The Keeper of Four Scythes — create four Scythe tokens",
				effects.Do(effects.CreateToken{Template: effects.ScytheEquipmentToken(), N: 4})),
		},
	})
}
