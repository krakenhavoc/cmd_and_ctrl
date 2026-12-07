package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chittering Illuminator — Enchantment Creature — Squirrel Glimmer {G}{G},
// 2/2 (Alchemy: Duskmourn, S82 seam S8-09, #6479):
//
//	"As long as Chittering Illuminator is at the top of your library, you
//	 may look at it any time and you may cast it.
//	 As long as the top card of your library is a creature card, you may
//	 look at it any time and you may cast it."
//
// The first line is the card's own, functioning from its owner's library
// (CR 113.6b, CastableFromLibraryTop): derived from the top card of each
// library, so its owner sees it and may cast it there, at its own timing
// and price, and not once another card is on top. The second is Oura, the
// Imitator's shape on the battlefield: the controller's look, gated on the
// top card being a creature card (LibraryTopVisibleIf), and a cast-only
// permission over a creature card on top.
//
// No simplification.
func init() {
	perm := effects.PlayFromTopOfYourLibrary(game.PermissionFilter{CreatureOnly: true},
		"Cast a creature card from the top of your library (Chittering Illuminator)")
	perm.CastOnly = true
	effects.Register(effects.Spec{
		OracleID:               "4b824a46-8f23-47ac-b9c5-18a884162a41",
		Name:                   "Chittering Illuminator",
		Completeness:           effects.CompletenessFull,
		CastableFromLibraryTop: true,
		LibraryTopVisible:      game.LibraryTopOwner,
		LibraryTopVisibleIf:    func(top game.Card) bool { return top.IsCreature() },
		CastPermissions:        []game.CastPermission{perm},
	})
}
