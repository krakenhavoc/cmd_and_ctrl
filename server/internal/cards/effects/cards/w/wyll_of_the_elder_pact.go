package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll of the Elder Pact — Legendary Creature — Human Warlock {3}{U}{R}{R}, 5/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479), a specialized
// Wyll, Pact-Bound Duelist (S7-07):
//
//	"When this creature specializes, you may sacrifice another creature or an
//	 artifact. When you do, return target instant or sorcery card from your
//	 graveyard to your hand."
//
// "When you do" is a reflexive trigger (CR 603.12), created only if a permanent was
// sacrificed; its target is chosen as it goes on the stack.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bf15a083-99ba-40e7-8cab-722ef1e39fb6",
		Name:         "Wyll of the Elder Pact",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Wyll of the Elder Pact — you may sacrifice another creature or an artifact; when you do, return target instant or sorcery card from your graveyard to your hand",
				effects.WyllMaySacrificeAnother("Wyll of the Elder Pact — sacrifice another creature or an artifact? When you do, return an instant or sorcery card from your graveyard to your hand", effects.WyllElderSacrificed)),
		},
	})
}
