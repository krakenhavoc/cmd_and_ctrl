package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Introductions Are in Order — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, choose one —
//	 • Search your library for a creature card, reveal it, put it into your
//	   hand, then shuffle.
//	 • You may put a creature card from your hand onto the battlefield."
//
// A modal triggered ability (CR 700.2, 603.3c): the mode is chosen as it goes on
// the stack. The first bullet is a tutor for a creature card (a search with a
// stated quality may find nothing, CR 701.23b) revealed into the archenemy's
// hand, then a shuffle; the second is an optional put from hand, chosen as the
// ability resolves.
//
// No simplification.
func init() {
	const name = "Introductions Are in Order"
	modes := effects.ChooseOne(
		effects.ModeWithPurpose(effects.ModeDoing("Search your library for a creature card, reveal it, put it into your hand, then shuffle.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.SearchLibrary{
					Player: item.Controller, Predicate: func(c game.Card) bool { return c.IsCreature() },
					Dest: game.ZoneHand, Limit: 1, Reveal: true, Shuffle: true,
					Source: item.SourceCardID, Reason: name + " — search your library for a creature card",
				}.Apply(ctx)
			}), game.Purpose{Tutors: 1}),
		effects.ModeDoing("You may put a creature card from your hand onto the battlefield.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.PutFromHandOntoBattlefield{
					Player: item.Controller, Match: effects.Creature(), Optional: true,
					Label: name + " — put a creature card from your hand onto the battlefield",
				}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "bb717898-c4eb-454d-a9a3-3651fefab21f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F215WithModes(effects.WhenYouSetThisSchemeInMotion(name+" — choose one: search for a creature card, or put a creature card from your hand onto the battlefield",
				func(*game.Game, *game.StackItem) error { return nil }), modes),
		},
	})
}
