package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Axavar, Fate Thief — Legendary Creature — Drix Pirate {2}{B}{R}, 4/3
// (Alchemy: Edge of Eternities):
//
//	"Void — At the beginning of your end step, if a nonland permanent left
//	 the battlefield this turn or a spell was warped this turn, discard a
//	 card, then heist target opponent's library.
//	 Warp {B/R}"
//
// Void is the intervening if (void.go, CR 603.4); the body discards first,
// then heists (heist.go, S7-05). Warp is the alternative cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "161c6317-f4b6-45a2-98ac-6340a374eac5",
		Name:             "Axavar, Fate Thief",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Warp("{B/R}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtYourEndStepIfVoid("Axavar, Fate Thief — discard a card, then heist target opponent's library", effects.HeistDiscardThen("Axavar, Fate Thief")),
				effects.HeistTargetOpponent(),
			),
		},
	})
}
