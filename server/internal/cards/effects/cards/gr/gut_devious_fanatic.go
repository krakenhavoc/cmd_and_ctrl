package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gut, Devious Fanatic — Legendary Creature — Goblin Shaman {4}{U}{R}{R}, 5/4 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized Gut,
// Fanatical Priestess (S7-07):
//
//	"When this creature specializes, create a token that's a copy of a creature card exiled with this
//	 creature, except it's 3/3 and has flying and haste. Sacrifice it at the
//	 beginning of your next end step."
//
// The trigger watches the specialization (WhenThisSpecializes). "Exiled
// with this creature" is the cards linked to this object (CR 607.2a), which
// Gut, Fanatical Priestess's "exile it instead" put there before it
// specialized; with more than one the controller chooses. The sacrifice is
// a delayed trigger at the controller's next end step (CR 603.7).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ed78e19-d512-4fca-83e9-ae68c5a28c07",
		Name:         "Gut, Devious Fanatic",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Gut, Devious Fanatic — a 3/3 token copy with flying and haste", effects.GutSpecializedTokenCopies("devious")),
		},
	})
}
