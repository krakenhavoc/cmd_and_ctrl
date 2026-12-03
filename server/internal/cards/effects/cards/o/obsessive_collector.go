package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Obsessive Collector — Creature — Spirit {3}{U}, 4/4 (Alchemy: Innistrad,
// S82 GAP7 batch f109, #6479):
//
//	"Flying, ward {2}
//	 Whenever Obsessive Collector deals combat damage to a player, seek a
//	 card with mana value equal to the number of cards in your hand."
//
// The hand is counted as the trigger resolves (CR 608.2h reads the game as
// it is then), and the seek (seek.go, seam S7-03) takes one card of the
// library at random whose mana value equals that number: a land and any
// other zero-value card for an empty hand. The sought card is not in the
// hand yet when it is counted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "294f4c23-d046-4f9d-81ad-446a9b09d75b",
		Name:            "Obsessive Collector",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Obsessive Collector — ward {2}"),
			effects.WheneverThisDealsCombatDamageToAPlayer("Obsessive Collector — seek a card with mana value equal to the number of cards in your hand",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.Seek{N: 1, Match: effects.S82F109ManaValueIs(effects.CardsInHand(ctx.Game, ctx.Controller()))}.Apply(ctx)
				}))),
		},
	})
}
