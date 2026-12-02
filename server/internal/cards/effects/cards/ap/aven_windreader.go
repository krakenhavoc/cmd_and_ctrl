package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Windreader — Creature — Bird Soldier Wizard {3}{U}{U}, 3/3 (Odyssey, S82
// gap batch d010, #5613):
//
//	"Flying
//	 {1}{U}: Target player reveals the top card of their library."
//
// The revealed card stays on top; it is shown to every player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8406b724-a824-4905-83e0-a6c02d7f72e3",
		Name:            "Aven Windreader",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}: Target player reveals the top card of their library.",
			Cost:    effects.ManaCost("{1}{U}"),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				player := effects.TargetedPlayer(ctx)
				if player == uuid.Nil {
					return nil
				}
				return effects.RevealTopOfLibrary{Player: player, N: 1, Reason: "Aven Windreader — the top card of their library"}.Apply(ctx)
			},
		}},
	})
}
