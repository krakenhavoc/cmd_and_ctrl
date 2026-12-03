package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jarsyl, Dark Age Scion — Legendary Creature — Human Wizard {1}{R}{G},
// 3/3 (Alchemy: The Brothers' War; S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 1
//	 At the beginning of combat on your turn, you may cast a spell with
//	 mana value equal to Jarsyl, Dark Age Scion's intensity from your
//	 graveyard without paying its mana cost. If you do, Jarsyl intensifies
//	 by 1."
//
// Intensity is seam S7-14 (game/intensity.go). The cast is offered during
// the trigger's resolution (CR 608.2g) over every spell in your graveyard
// whose mana value is the intensity then, spent by one cast; "If you do"
// is the grant's follow-up, which runs only when a spell is cast through
// it (F188JarsylCast).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "a38ee1da-bdc7-4893-88f6-d23ed30b7418",
		Name:              "Jarsyl, Dark Age Scion",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(1),
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Jarsyl, Dark Age Scion — you may cast a spell with mana value equal to its intensity from your graveyard without paying its mana cost",
				effects.F188JarsylCast),
		},
	})
}
