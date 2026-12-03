package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gut, Zealous Fanatic — Legendary Creature — Goblin Shaman {4}{R}{R}{W}, 5/4 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized Gut,
// Fanatical Priestess (S7-07):
//
//	"When this creature specializes, create two tokens that are copies of a creature card exiled with
//	 this creature, except they're 2/2 and have haste. Sacrifice them at the
//	 beginning of your next end step."
//
// The trigger watches the specialization (WhenThisSpecializes). "Exiled
// with this creature" is the cards linked to this object (CR 607.2a), which
// Gut, Fanatical Priestess's "exile it instead" put there before it
// specialized; with more than one the controller chooses. The sacrifice is
// a delayed trigger at the controller's next end step (CR 603.7).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e6630bc-5859-417c-b469-816c57d360ee",
		Name:         "Gut, Zealous Fanatic",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Gut, Zealous Fanatic — two 2/2 token copies with haste", effects.GutSpecializedTokenCopies("zealous")),
		},
	})
}
