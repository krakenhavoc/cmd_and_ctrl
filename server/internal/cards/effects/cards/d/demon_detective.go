package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Demon Detective — Creature — Demon Detective {1}{B}, 4/4 (Unknown Event playtest):
//
//	"You can't cast Demon Detective unless all of your commanders have been revealed.
//	 Flying"
//
// "If all your commanders have been revealed" is the engine's CommandersAllRevealedForEffect: every commander
// begins the game face up (CR 903.6), so it is yes for every seated player (S7-22, docs/adding-cards.md).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6bb6ca7f-e16a-4258-b4c5-6d1c08e9e6f8",
		Name:            "Demon Detective",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		CastCondition: func(g *game.Game, controller uuid.UUID, _ game.Card) bool {
			return g.CommandersAllRevealedForEffect(controller)
		},
		CastConditionLabel: "You can't cast Demon Detective unless all of your commanders have been revealed.",
	})
}
