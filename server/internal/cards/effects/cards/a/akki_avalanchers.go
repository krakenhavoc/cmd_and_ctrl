package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Akki Avalanchers — Creature — Goblin Warrior {R}, 1/1 (Champions of
// Kamigawa, S82 #5603):
//
//	"Sacrifice a land: This creature gets +2/+0 until end of turn.
//	 Activate only once each turn."
//
// The cost is Aggressive Mining's sacrificed land and the limit its once-each-
// turn activation condition (counted per activation label, so a second
// Avalanchers has its own); the pump is Rust Monster's.
//
// No simplification.
func init() {
	const label = "Sacrifice a land: This creature gets +2/+0 until end of turn. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "5a98decb-30ba-4c34-a88a-424b7f4e03bc",
		Name:         "Akki Avalanchers",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Purpose:   game.Purpose{Answers: game.AnswerSacOutlet | game.AnswerPump, Pump: &game.Pump{Power: 2}},
			Cost:      effects.B08SacrificeALand(),
			Condition: effects.OncePerTurnActivation(label),
			Effect:    effects.ThisGetsUntilEndOfTurn(2, 0, "Akki Avalanchers — +2/+0"),
		}},
	})
}
