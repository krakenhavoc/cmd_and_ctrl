package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hanweir Garrison — Creature — Human Soldier {2}{R}, 2/3 (EDHREC
// rank 4257):
//
//	"Whenever this creature attacks, create two 1/1 red Human creature
//	 tokens that are tapped and attacking.
//	 (Melds with Hanweir Battlements.)"
//
// Three mana that turns every attack into six power of damage, and
// leaves two bodies behind for the sacrifice deck. It is the token
// half of a meld pair, but the Garrison is played on its own merits —
// most decks that run it never see the Battlements.
//
// The tokens enter TAPPED AND ATTACKING, and their controller chooses
// what each attacks (CR 508.4), what the Garrison attacked asked about
// first. They were never DECLARED as attackers, so "whenever a creature
// attacks" triggers do not fire for them, the Garrison's own included,
// which is what keeps it from making tokens forever.
//
// The reminder line is the other half of Hanweir Battlements' meld
// ability (CR 701.42, 712.5b; ADR 0145, #2699): the Battlements' {3}{R}{R}
// exiles both and returns them as Hanweir, the Writhing Township. The
// attack trigger is shared with the Township
// (whenThisAttacksTokensTappedAndAttacking, meld.go).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7cb29569-48e1-4782-9906-fad155ebfafe",
		Name:         "Hanweir Garrison",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisAttacksTokensTappedAndAttacking("Hanweir Garrison — two tapped and attacking Humans", "1/1 red Human", 2),
		},
	})
}
