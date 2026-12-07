package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Head of Security (Rank) — Rank (Black Lotus Unknown Planechase, GAP7
// batch f236, seam S7-21, #6479):
//
//	"Weapons Hot — Attacking nontoken creatures you control get +1/+0.
//	 Confine to Quarters — {2}: Remove all attacking creatures from combat.
//	 Activate only once."
//
// A Rank card in its owner's command zone (game/rank.go). Weapons Hot is a
// static that affects the game from there. Confine to Quarters is
// activated from the command zone, once per game, and takes every
// attacking creature out of combat, whoever controls it (CR 506.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d34d5c46-8c87-4724-b79e-7c950ac91d85",
		Name:         "Head of Security (Rank)",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttackingNontokenCreaturesYouControlGetPower(1)},
		Activated: []effects.ActivatedAbility{{
			Label:    "Confine to Quarters — {2}: Remove all attacking creatures from combat. Activate only once.",
			Zones:    effects.RankZone,
			Purpose:  game.Purpose{Answers: game.AnswerPrevent},
			Cost:     effects.ManaCost("{2}"),
			OnlyOnce: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RemoveAllAttackingCreaturesFromCombat(effects.NewContext(g, item))
			},
		}},
	})
}
