package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Atsushi, the Blazing Sky — Legendary Creature — Dragon Spirit {2}{R}{R},
// 4/4:
//
//	"Flying, trample
//	 When Atsushi dies, choose one —
//	 • Exile the top two cards of your library. Until the end of your
//	   next turn, you may play those cards.
//	 • Create three Treasure tokens."
//
// Ao, the Dawn Sky's modal dies trigger: the mode is chosen as the trigger
// goes on the stack (CR 603.3c) and each bullet declares its own body. The
// first is Reckless Impulse's exile (ExileTopNUntilYourNextTurn, ADR 0063's
// "your next turn" window); the second is three Treasures. Each is a declared
// step, so the trigger-order check reads the bullet chosen (#8743).
//
// No simplification.
func init() {
	dies := effects.WhenThisDies("Atsushi, the Blazing Sky — choose one",
		effects.Do())
	dies.Modes = effects.ChooseOne(
		effects.ModeSteps("Exile the top two cards of your library. Until the end of your next turn, you may play those cards.", nil,
			effects.ExileTopYouMayPlay{N: 2, Window: effects.ImpulseUntilEndOfYourNextTurn}),
		effects.ModeSteps("Create three Treasure tokens.", nil,
			effects.CreateToken{Template: effects.TreasureToken(), N: 3}),
	)
	effects.Register(effects.Spec{
		OracleID:        "535f405d-94df-4f45-aedc-b331103720b7",
		Name:            "Atsushi, the Blazing Sky",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered:       []game.TriggeredAbility{dies},
	})
}
