package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pulsating Illusion — Creature — Illusion {4}{U}, 0/1 (Odyssey, S82 gap batch
// d019, #5613):
//
//	"Flying
//	 Discard a card: This creature gets +4/+4 until end of turn. Activate only
//	 once each turn."
//
// The discard is the cost; the once-each-turn limit counts activations (CR
// 602.1b), as Barbarian Bully's does.
func init() {
	const label = "Discard a card: This creature gets +4/+4 until end of turn. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:        "17f78719-d86a-4a00-b83f-7a06bec844f7",
		Name:            "Pulsating Illusion",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Cost:      effects.DiscardACard(),
			Purpose:   game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 4, Toughness: 4}},
			Condition: effects.OncePerTurnActivation(label),
			Effect:    effects.ThisGetsUntilEndOfTurn(4, 4, "Pulsating Illusion — +4/+4"),
		}},
	})
}
