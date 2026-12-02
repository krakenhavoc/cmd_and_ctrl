package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Case of the Lost Witness — Enchantment — Case {1}{U} (Mystery Booster
// Commander, S82 gap batch d126, #5460):
//
//	"When this Case enters, conjure four cards named Fblthp, the Lost into
//	 your library, then shuffle. Draw a card.
//	 To solve — You control a legendary Homunculus. (If unsolved, solve at
//	 the beginning of your end step.)
//	 Solved — You may look at the top card of your library any time and you
//	 may play lands and cast spells from the top of your library."
//
// The entry trigger is the #5948 conjure of four Fblthp records into the
// library, a shuffle, and the draw, in the printed order, as one
// resolution. The solved line is Case of the Locked Hothouse's: a private
// look (LibraryTopVisibleWhen) and one gated permission over every card
// type (Bolas's Citadel's empty filter), so ordinary timing and costs
// apply (CR 401.5, 305.1). The solve condition reads the controller's
// permanents at the end step and again on resolution (CR 603.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "2215d2f4-0b85-43f3-a0b1-19f89adea3ca",
		Name:                  "Case of the Lost Witness",
		Completeness:          effects.CompletenessFull,
		LibraryTopVisible:     game.LibraryTopOwner,
		LibraryTopVisibleWhen: effects.Solved(),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Case of the Lost Witness — conjure four cards named Fblthp, the Lost into your library, then shuffle; draw a card",
				effects.Do(effects.CheckConjure("Case of the Lost Witness", effects.Conjure{
					Names:   []string{"Fblthp, the Lost", "Fblthp, the Lost", "Fblthp, the Lost", "Fblthp, the Lost"},
					Zone:    game.ZoneLibrary,
					Shuffle: true,
				}), effects.DrawCards{N: 1})),
			effects.ToSolve("Case of the Lost Witness — to solve: you control a legendary Homunculus",
				func(g *game.Game, controller, _ uuid.UUID) bool {
					return len(effects.PermanentsControlledByMatching(g, controller, effects.And(effects.Legendary(), effects.Subtype("Homunculus")))) > 0
				}),
		},
		GatedCastPermissions: []game.CastPermissionGate{{
			Permission: effects.PlayFromTopOfYourLibrary(game.PermissionFilter{},
				"Play a land or cast a spell from the top of your library (Case of the Lost Witness)"),
			ActiveWhen: effects.Solved(),
		}},
	})
}
