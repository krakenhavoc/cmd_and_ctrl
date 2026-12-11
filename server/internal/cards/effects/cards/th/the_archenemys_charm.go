package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Archenemy's Charm — Instant {B}{B}{B} (unk):
//
//	"Choose a scheme and set it into motion —
//	 • Choose Your Demise
//	 • Every Hope Shall Vanish
//	 • Make Yourself Useful"
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): the chosen scheme comes from the catalog, outside the game, and
// is set in motion by its caster under ADR 0231's rules even when the
// caster is not the archenemy; afterwards it leaves the game, since there
// is no scheme deck to return it to (game.SetCatalogSchemeInMotionForEffect).
// Each mode is one of the three schemes, all catalog cards; its "when you
// set this scheme in motion" ability triggers as it is set in motion.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "26ffb2ab-615f-4f6a-b5f7-a8ff3409304b",
		Name:            "The Archenemy's Charm",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Answers: game.AnswerRemove},
		CaveatIsReading: true,
		Caveats:         []string{"The scheme comes from outside the game, you set it in motion even if you aren't the archenemy, and it then leaves the game."},
		Modes: effects.ChooseOne(
			effects.Mode("Choose Your Demise"),
			effects.Mode("Every Hope Shall Vanish"),
			effects.Mode("Make Yourself Useful"),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for i, oracle := range archenemysCharmSchemes {
				if ctx.HasMode(i) {
					ctx.Game.SetCatalogSchemeInMotionForEffect(item.Controller, oracle)
				}
			}
			return nil
		},
	})
}

// archenemysCharmSchemes are the three schemes' oracle IDs, in mode order:
// Choose Your Demise, Every Hope Shall Vanish, Make Yourself Useful.
var archenemysCharmSchemes = []string{
	"af7aa378-efab-47ed-91ed-c10ea9798d18",
	"f24b52b8-b5e0-40b6-a058-91bb42f80f16",
	"1e502010-4cea-485b-ac89-abcbc725ba13",
}
