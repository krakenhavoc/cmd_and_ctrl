package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Teller of Tales — Creature — Spirit {3}{U}{U}, 3/3 (Champions of Kamigawa,
// #5603):
//
//	"Flying
//	 Whenever you cast a Spirit or Arcane spell, you may tap or untap target
//	 creature."
//
// The ki cycle's cast trigger with Mind Over Matter's "you may tap or untap".
func init() {
	const label = "Teller of Tales — you may tap or untap target creature"
	effects.Register(effects.Spec{
		OracleID:        "ca9d1d85-1b29-4779-9036-e4db6d330e71",
		Name:            "Teller of Tales",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, effects.B38TapOrUntapTarget("Teller of Tales")), effects.TargetCreature("target creature")),
		},
	})
}
