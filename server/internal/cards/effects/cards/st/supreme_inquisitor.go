package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Supreme Inquisitor — Creature — Human Wizard {3}{U}{U}, 1/3 (Onslaught, S82, #5610):
//
//	"Tap five untapped Wizards you control: Search target player's library for
//	 up to five cards and exile them. Then that player shuffles."
//
// Jester's Cap's search of another player's library (SearchLibrary.LibraryOwner,
// up to five into exile, then the library's owner shuffles) behind a tap-five
// cost over Wizards. The cost has no {T} symbol, so the Inquisitor may tap itself
// as one of the five and a Wizard that arrived this turn may pay it (CR 302.6).
// Any player may be targeted, the controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4460962e-c9cd-4cfd-b227-4278ee636206",
		Name:         "Supreme Inquisitor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "Tap five untapped Wizards you control: Search target player's library for up to five cards and exile them. Then that player shuffles.",
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  5,
				Filter: effects.TargetPermanent("five untapped Wizards you control", effects.Creature(), effects.OfCreatureType("Wizard")),
				Label:  "five untapped Wizards you control",
			}},
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:       ctx.Controller(),
					LibraryOwner: item.Targets[0].ID,
					Dest:         game.ZoneExile,
					Limit:        5,
					Shuffle:      true,
					Reason:       "Supreme Inquisitor — search target player's library for up to five cards and exile them",
				}.Apply(ctx)
			},
		}},
	})
}
