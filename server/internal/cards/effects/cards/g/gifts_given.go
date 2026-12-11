package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gifts Given — Instant {3}{U} (Holiday Hijinks, S82 gap7 batch f044, #6479):
//
//	"Search target opponent's library for four cards with different names and reveal them. That
//	 player chooses two of those cards. Put the chosen cards into the player's graveyard and the rest
//	 into your hand. Then that player shuffles their library."
//
// Gifts Ungiven with the roles of the two players swapped. The search is the caster's, over the
// opponent's library, for up to four cards with different names (CR 701.23); the revealed cards stay
// in the library while the opponent picks two. The chosen two go to a graveyard and the rest to a
// hand, and a card is always put into its OWNER's graveyard or hand (CR 400.3): they are all the
// opponent's cards, so "your hand" is the opponent's hand. Then the opponent's library is shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e717c42b-3177-42e1-83c1-11da11d62aa5",
		Name:         "Gifts Given",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.SearchLibraryThenForEffect(game.SearchLibrarySpec{
				Player:       ctx.Controller(),
				LibraryOwner: victim,
				Source:       ctx.Source(),
				Dest:         game.ZoneLibrary,
				HoldFound:    true,
				Limit:        4,
				UpTo:         true,
				Reveal:       true,
				Rule:         effects.SearchRuleDifferentNames,
				Reason:       "Gifts Given — search target opponent's library for four cards with different names",
				ThenTail:     ctx.ItemTail(giftsGivenFound),
			})
		},
	})
}

// giftsGivenFound asks the searched player to choose two of the revealed cards. An on-disk key.
var giftsGivenFound = effects.CardTail("tail/gifts-given-found", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	victim := uuid.Nil
	if len(o.IDs) > 0 {
		if c, ok := g.LookupCardForEffect(o.IDs[0]); ok {
			victim = c.Owner
		}
	}
	if victim == uuid.Nil {
		return nil
	}
	n := min(2, len(o.IDs))
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  victim,
		Source:   ctx.Source(),
		Question: "Gifts Given — choose two of the revealed cards to put into your graveyard; the rest go to your hand",
		Cards:    o.IDs,
		Min:      n,
		Max:      n,
		LiveZone: game.ZoneLibrary,
		ThenKey:  giftsGivenChosen,
		Carry:    o.IDs,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

// giftsGivenChosen settles the pick: the chosen cards into the graveyard, the rest into the hand,
// each of its owner's, then the shuffle. An on-disk key.
var giftsGivenChosen = game.RegisterChooseCardsThen("choose-cards/s82-old-f044-gifts-given-chosen",
	func(g *game.Game, r game.CardsChosen) error {
		chosen := map[uuid.UUID]bool{}
		for _, id := range r.Picked {
			chosen[id] = true
			if err := g.PutFromLibraryIntoGraveyardForEffect(r.Chooser, id); err != nil {
				return err
			}
		}
		var rest []uuid.UUID
		for _, id := range r.Carry {
			if !chosen[id] {
				rest = append(rest, id)
			}
		}
		g.TakeFromLibraryToHandForEffect(r.Chooser, rest)
		return g.ShuffleLibraryForEffect(r.Chooser)
	})
