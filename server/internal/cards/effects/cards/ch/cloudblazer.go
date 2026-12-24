package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cloudblazer — Creature — Human Scout {3}{W}{U}, 2/2 (EDHREC rank
// 3505):
//
//	"Flying
//	 When this creature enters, you gain 2 life and draw two cards."
//
// Mulldrifter with a life gain. The entry trigger gains the life and
// then draws, in printed order, so a "whenever you gain life" payoff
// sees the gain before the cards arrive.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f84d1291-1f82-4b67-a26e-b79624b4ce1d",
		Name:            "Cloudblazer",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Draws: 2, LifeGain: 2}, // #8029: its enters trigger, as Mulldrifter declares its draws
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Cloudblazer — gain 2 life and draw two cards", effects.B33GainLifeThenDraw(2, 2)),
		},
	})
}
