package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lila, Hospitality Hostess — Legendary Creature — Elf Employee {2}{G}{W},
// 3/3 (Unfinity, S82 f160, #6479):
//
//	"You may look at the top card of your library any time.
//	 You may cast common spells from the top of your library.
//	 Guests you control get +1/+1."
//
// "Common" is the rarity of the printing the card was drawn from
// (game.PrintedFacts, S7-10; PermissionFilter.PrintedRarity), so a card
// with no printing is not common. Lands are played, not cast, so none is
// offered. The Guest anthem is a lord over Guests its controller controls,
// Lila included only if she is one (she is an Elf Employee).
func init() {
	effects.Register(effects.Spec{
		OracleID:          "a3a68f59-f716-4f5e-80f1-e7a80b77dd77",
		Name:              "Lila, Hospitality Hostess",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopOwner,
		CastPermissions: []game.CastPermission{
			effects.PlayFromTopOfYourLibrary(
				game.PermissionFilter{NonLandOnly: true, PrintedRarity: "common"},
				"Cast a common spell from the top of your library (Lila, Hospitality Hostess)"),
		},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Guest"}, YoursOnly: true}, 1, 1),
		},
	})
}
