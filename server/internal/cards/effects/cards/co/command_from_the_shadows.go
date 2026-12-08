package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Command From the Shadows — Conspiracy (Unknown Event playtest, S82 GAP10
// seam S10-03, #6479):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Players play with each of their commanders face down and secret until
//	 they cast them for the first time. (Be sure to tell your opponent
//	 you're using this right at the beginning of the game, so they don't
//	 reveal their commanders to you yet!)"
//
// A conspiracy listed in the sideboard starts the game face up among its
// owner's conspiracies (ADR 0227). Spec.SecretCommanders: at a table where
// one does, every commander in a command zone is known to its owner alone
// as the game begins (game/secret_commanders.go), so every other player and
// every spectator sees a card back with no name, colours or commander mark;
// its first cast puts it on the stack, a public zone, and every player
// knows it from then on. The lobby's seat line names no seat's commanders
// but the viewer's own from the moment such a deck is seated
// (internal/lobby), which is the reminder text's "tell your opponent ...
// so they don't reveal their commanders to you yet", done for them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "2874b19b-8b22-48a2-a410-f7a29f8f738b",
		Name:             "Command From the Shadows",
		Completeness:     effects.CompletenessFull,
		SecretCommanders: true,
	})
}
