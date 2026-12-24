package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Emeria Angel — Creature — Angel {2}{W}{W}, 3/3 (EDHREC rank 1995):
//
//	"Flying
//	 Landfall — Whenever a land you control enters, you may create a
//	 1/1 white Bird creature token with flying."
//
// The landfall Bird factory. The trigger is the Tireless Provisioner
// shape — a land entering under the source's controller — with the
// "may" as a real prompt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ea6616e4-db8d-4905-80f8-cb0162906850",
		Name:            "Emeria Angel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.LandfallPaying("Emeria Angel — create a Bird", game.LandfallPayoff{Tokens: 1, TokenPower: 1, TokenToughness: 1, TokenKeywords: "flying"}, effects.Do(effects.CreateToken{
				Template: effects.TokenCard("1/1 white Bird with flying"),
				N:        1,
			})), "Emeria Angel — create a 1/1 Bird with flying?"),
		},
	})
}
