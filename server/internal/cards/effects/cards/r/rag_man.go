package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rag Man — Creature — Human Minion {2}{B}{B}, 2/1 (The Dark, S82 OLD b858, #5638):
//
//	"{B}{B}{B}, {T}: Target opponent reveals their hand and discards a creature card at random.
//	 Activate only during your turn."
//
// The hand is revealed, then one creature card in it is picked at random (CR 701.9b) and discarded;
// a hand with no creature card loses nothing. Your own turn only, any step of it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8132c521-44e2-4fc0-b3de-e5b92d04463a",
		Name:         "Rag Man",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{B}{B}{B}, {T}: Target opponent reveals their hand and discards a creature card at random. Activate only during your turn.",
			Cost:      effects.Plus(effects.ManaCost("{B}{B}{B}"), effects.TapCost()),
			Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
			Condition: effects.DuringYourTurn(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.OldB858RevealHandDiscardRandomCreature(effects.NewContext(g, item))
			},
		}},
	})
}
