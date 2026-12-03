package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll of the Blade Pact — Legendary Creature — Human Warlock {3}{R}{R}{R}, 5/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479), a specialized
// Wyll, Pact-Bound Duelist (S7-07):
//
//	"When this creature specializes, you may sacrifice another creature or an
//	 artifact. If you do, untap Wyll of the Blade Pact. After this main phase,
//	 there is an additional combat phase followed by an additional main phase."
//
// The sacrifice is asked as the ability resolves; only a permanent that really went
// untaps Wyll and adds the combat and main phases (CR 500.8, 505.1).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1cdb8fa-adae-47c1-a81d-d296590d8280",
		Name:         "Wyll of the Blade Pact",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Wyll of the Blade Pact — you may sacrifice another creature or an artifact; if you do, untap it and add an additional combat phase and main phase",
				effects.WyllMaySacrificeAnother("Wyll of the Blade Pact — sacrifice another creature or an artifact? If you do, untap Wyll and get an additional combat phase and main phase", effects.WyllBladeSacrificed)),
		},
	})
}
