package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gut, Furious Fanatic — Legendary Creature — Goblin Shaman {4}{R}{R}{R}, 5/4 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized Gut,
// Fanatical Priestess (S7-07):
//
//	"When this creature specializes, create a token that's a copy of a creature card exiled with this
//	 creature, except it has double strike and haste. Sacrifice it at the
//	 beginning of your next end step."
//
// The trigger watches the specialization (WhenThisSpecializes). "Exiled
// with this creature" is the cards linked to this object (CR 607.2a), which
// Gut, Fanatical Priestess's "exile it instead" put there before it
// specialized; with more than one the controller chooses. The sacrifice is
// a delayed trigger at the controller's next end step (CR 603.7).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "726f5183-70f4-48d1-b34b-bd0b98ce4233",
		Name:         "Gut, Furious Fanatic",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Gut, Furious Fanatic — a token copy with double strike and haste", effects.GutSpecializedTokenCopies("furious")),
		},
	})
}
