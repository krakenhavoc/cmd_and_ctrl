package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Windriddle Palaces — Plane — Belenon (Planechase Anthology, S82 seam
// S8-09, #6479):
//
//	"Players play with the top card of their libraries revealed.
//	 You may play lands and cast spells from the top of any player's
//	 library.
//	 Whenever chaos ensues, each player mills a card."
//
// A plane (ADR 0216 §6). The first line is Field of Dreams' clause read
// from the command zone (CR 901.7): every library's top card is revealed
// to every player. The second is a standing permission the planar
// controller holds (CR 901.6) over the top of every library
// (CastPermission.AllLibraries), lands and spells alike: a land is played
// with the planar controller's land play (CR 305.2), and a spell is cast
// at its own timing and price, its controller the caster. The chaos
// ability mills each player one card, in APNAP order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "e4b941d1-60cb-4e14-89a4-62a9785f6eda",
		Name:              "Windriddle Palaces",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopRevealedEachPlayer,
		CastPermissions: []game.CastPermission{{
			Zone:             game.ZoneLibrary,
			TopOfLibraryOnly: true,
			AllLibraries:     true,
			Label:            "Play lands and cast spells from the top of any player's library (Windriddle Palaces)",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Windriddle Palaces — each player mills a card",
				func(g *game.Game, item *game.StackItem) error { return effects.B02EachPlayerMills(g, item, 1) }),
		},
	})
}
