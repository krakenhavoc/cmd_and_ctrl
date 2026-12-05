package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll of the Celestial Pact — Legendary Creature — Human Warlock {3}{R}{R}{W}, 5/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479), a specialized
// Wyll, Pact-Bound Duelist (S7-07):
//
//	"When this creature specializes, you may sacrifice another creature or an
//	 artifact. When you do, return target creature card from your graveyard to
//	 the battlefield. It gains haste. If its mana value is 4 or greater,
//	 sacrifice it at the beginning of your next end step."
//
// "When you do" is a reflexive trigger (CR 603.12), created only if a permanent was
// sacrificed; its target is chosen as it goes on the stack. The returned card gains
// haste with no stated duration (CR 611.2a), and a mana value of 4 or more is
// sacrificed at the beginning of your next end step.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a74d6cb3-e2e0-4deb-8fce-971a341c1999",
		Name:         "Wyll of the Celestial Pact",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Wyll of the Celestial Pact — you may sacrifice another creature or an artifact; when you do, return target creature card from your graveyard to the battlefield",
				effects.WyllMaySacrificeAnother("Wyll of the Celestial Pact — sacrifice another creature or an artifact? When you do, return a creature card from your graveyard to the battlefield", effects.WyllCelestialSacrificed)),
		},
	})
}
