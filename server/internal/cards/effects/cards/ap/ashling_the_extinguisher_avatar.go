package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashling, the Extinguisher Avatar — Vanguard (MTGO Vanguard, hand +1, life -3):
//
//	"{5}: Destroy all nonland permanents. Activate only once and only
//	 during your turn."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). "Only once" is once in the game (OnlyOnce, as First
// Little Pig's), and the timing is its owner's own turn. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c9c4dc2a-6696-4349-837f-8d17f2d5cf84",
		Name:         "Ashling, the Extinguisher Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{5}: Destroy all nonland permanents. Activate only once and only during your turn.",
			Zones:     effects.VanguardZone,
			Purpose:   game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy}},
			Cost:      effects.ManaCost("{5}"),
			OnlyOnce:  true,
			Condition: effects.DuringYourTurn(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyAllMatching{Match: effects.Nonland()}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
