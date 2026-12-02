package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cursed Monstrosity — Creature — Horror {4}{B}, 4/3 (Odyssey, S82 gap batch
// d012, #5613):
//
//	"Flying
//	 Whenever this creature becomes the target of a spell or ability, sacrifice it
//	 unless you discard a land card."
//
// Skulking Ghost's trigger with a choice (CR 118.12a): discard a land card from
// hand, or sacrifice. With no land card in hand it is sacrificed; the discard is
// never forced on a player who prefers the sacrifice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "16e03598-30bf-4b6c-9b88-36c3c5c010dd",
		Name:            "Cursed Monstrosity",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, effects.Self, "Cursed Monstrosity — sacrifice it unless you discard a land card", effects.OldD012CursedMonstrosity),
		},
	})
}
