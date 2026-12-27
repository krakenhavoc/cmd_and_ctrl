package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Resilient Wanderer — Creature — Human Nomad {2}{W}{W}, 2/3 (Odyssey, S82 gap
// batch d019, #5613):
//
//	"First strike
//	 Discard a card: This creature gains protection from the color of your choice
//	 until end of turn."
//
// The discard is the cost; the colour is chosen as the ability resolves
// (ChooseProtectionColorFor), as the colour the Wanderer is protected from.
func init() {
	const name = "Resilient Wanderer"
	effects.Register(effects.Spec{
		OracleID:        "cb1e5b14-e440-4ca9-b3f4-e770e158bf69",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: This creature gains protection from the color of your choice until end of turn.",
			Cost:    effects.DiscardACard(),
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				effects.ChooseProtectionColorFor(ctx, item.Controller, item.SourceCardID, name, name+" — choose a color")
				return nil
			},
		}},
	})
}
