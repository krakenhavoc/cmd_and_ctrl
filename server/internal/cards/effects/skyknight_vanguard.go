package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skyknight Vanguard — Creature — Human Knight {R}{W}, 2/2 (EDHREC
// rank 3861):
//
//	"Flying
//	 Whenever this creature attacks, create a 1/1 white Soldier
//	 creature token that's tapped and attacking."
//
// Adeline's second ability at one seat's worth of scale: where
// Adeline reads "whenever YOU attack" and makes one token per
// opponent, this reads "whenever THIS CREATURE attacks" and makes
// exactly one, attacking whatever its controller chooses.
// The pair is worth having in the catalog together — they are the two
// halves of the same template and they take different triggers,
// WheneverThisAttacks against the OncePerBatch dedup, which is how
// you find out the distinction is real.
//
// The token enters TAPPED AND ATTACKING, and its controller chooses what
// it attacks (CR 508.4), what this creature attacked asked about first. It
// was never DECLARED as an attacker, so "whenever a creature attacks"
// triggers do not fire for it, as printed.
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:        "9180f77f-c288-4a24-a35d-a16270b3d737",
		Name:            "Skyknight Vanguard",
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			WheneverThisAttacks("Skyknight Vanguard — a tapped and attacking Soldier",
				func(g *game.Game, item *game.StackItem) error {
					return TappedAttackingTokensOfYourChoice(NewContext(g, item), "Skyknight Vanguard", TokenCard("1/1 white Soldier"), 1)
				}),
		},
	})
}
