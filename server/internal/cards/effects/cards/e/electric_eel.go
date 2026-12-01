package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Electric Eel — Creature — Fish {U}, 1/1 (The Dark, S82 OLD b857, #5638):
//
//	"When this creature enters, it deals 1 damage to you.
//	 {R}{R}: This creature gets +2/+0 until end of turn and deals 1 damage to you."
//
// The enters trigger is mandatory; the pump row is mana-only and repeatable, and its damage is
// the Eel's own, to its controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad8213db-074d-475c-b94a-9f1e81c8f4fd",
		Name:         "Electric Eel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Electric Eel — it deals 1 damage to you", func(g *game.Game, item *game.StackItem) error {
				return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 1}.Apply(effects.NewContext(g, item))
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}{R}: This creature gets +2/+0 until end of turn and deals 1 damage to you.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 2}},
			Cost:    effects.ManaCost("{R}{R}"),
			Effect:  effects.OldB857ThisPumpedAndYouTakeDamage(2, 0, "Electric Eel — +2/+0 until end of turn", 1),
		}},
	})
}
