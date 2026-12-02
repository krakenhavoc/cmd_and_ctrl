package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boneshard Slasher — Creature — Horror {1}{B}, 1/1 (Torment, S82 gap d001,
// #5612):
//
//	"Flying
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +2/+2 and has 'When this creature becomes the target of
//	 a spell or ability, sacrifice it.'"
//
// Treacherous Vampire's threshold pair: the layer 7c self-modifier and a layer 6
// self-grant of one triggered ability, read as it stood on the battlefield (CR
// 603.10a).
//
// No simplification.
func init() {
	grant, static := effects.S82OldD001ThresholdSelfSacrificeWhenTargeted("Boneshard Slasher", "boneshard-slasher/sacrifice-when-targeted")
	effects.Register(effects.Spec{
		OracleID:        "1098ff82-8cad-4283-8493-5492f12ea200",
		Name:            "Boneshard Slasher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants:          []effects.AbilityGrant{grant},
		Static:          []game.StaticAbility{effects.FraThresholdSelfPT(2, 2), static},
	})
}
