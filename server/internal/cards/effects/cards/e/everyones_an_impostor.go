package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Everyone's an Impostor — Conspiracy (Unknown Event, GAP7 batch f245,
// #6479):
//
//	"(Start the game with this Conspiracy face up in the command zone. It
//	 doesn't count toward your minimum deck size.)
//	 All creatures have changeling. (Yes, we know this doesn't actually
//	 work. Okay, Gavin didn't know, but we'll humor him.)"
//
// A face-up conspiracy (CR 315.5, ADR 0227): it starts in its owner's
// command zone from the sideboard and its statics work from there. Changeling
// is every creature type (CR 702.73a), so the grant is both halves, as
// Maskwood Nexus' is: the layer-4 "every creature type" mark, which is what
// every type check reads, and the layer-6 keyword, which is what the card
// shows and what "has changeling" asks. Both go to every creature on the
// battlefield, whoever controls it. The deck-size half of the reminder text
// is the deck checker's (internal/deck/conspiracy_deck.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b36bed9-ca10-49ef-b63d-513cc7e9ab94",
		Name:         "Everyone's an Impostor",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer4Type,
				Label:     "All creatures are every creature type.",
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() },
				Apply:     effects.ApplyAllCreatureTypes,
			},
			func() game.StaticAbility {
				ab := effects.KeywordGrant(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, "changeling")
				ab.Label = "All creatures have changeling."
				return ab
			}(),
		},
	})
}
