package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oura, the Imitator — Legendary Creature — Faerie Noble {1}{U}{B}, 2/3
// (Alchemy: Edge of Eternities, S82 GAP7 f095, #6479):
//
//	"Flash
//	 Flying, lifelink
//	 As long as the top card of your library is a Faerie or instant card, you
//	 may look at it any time and you may cast it.
//	 You may cast Faerie spells as though they had flash."
//
// The look is the controller's LibraryTopOwner, gated by the top card itself
// (Spec.LibraryTopVisibleIf: a Faerie or instant card, as the card is read
// now), so nothing shows while the top card is anything else. The cast
// permission is two standing "from the top of your library" permissions, one
// for Faerie spells and one for instants, each opened only for a card its
// filter passes. The timing rule is Breath of the Sleepless's, for Faerie
// spells.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "c578ac2f-1d38-4cee-8687-8566373b005d",
		Name:              "Oura, the Imitator",
		Purpose:           game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:      effects.CompletenessFull,
		PrintedKeywords:   []string{"flash", "flying", "lifelink"},
		LibraryTopVisible: game.LibraryTopOwner,
		LibraryTopVisibleIf: func(top game.Card) bool {
			return top.HasSubtype("Faerie") || top.HasCardType("instant")
		},
		CastPermissions: []game.CastPermission{
			effects.PlayFromTopOfYourLibrary(game.PermissionFilter{CreatureType: "Faerie"},
				"Cast a Faerie spell from the top of your library (Oura, the Imitator)"),
			effects.PlayFromTopOfYourLibrary(game.PermissionFilter{CardType: "instant"},
				"Cast an instant spell from the top of your library (Oura, the Imitator)"),
		},
		CastTimings: []game.CastTimingRule{
			effects.CastKindAsThoughFlash(game.PermissionFilter{CreatureType: "Faerie"},
				"You may cast Faerie spells as though they had flash."),
		},
	})
}
