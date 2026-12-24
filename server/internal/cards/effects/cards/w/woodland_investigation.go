package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Woodland Investigation — Sorcery {G} (Alchemy: Murders at Karlov Manor;
// S82 GAP7 batch f127, #6479):
//
//	"Search your library for a basic land card, reveal it, put it into your
//	 hand, then shuffle. It perpetually becomes a Clue artifact in addition
//	 to its other types and gains '{2}, Sacrifice this permanent: Draw a
//	 card.'"
//
// The search is the ordinary one (a basic land, revealed, into the hand,
// then a shuffle), and its keyed tail is told the card found. That card
// perpetually (S7-04) becomes an artifact and a Clue besides its other
// types, and gains a bundle this card registers (ADR 0093): the activated
// ability, which works once it is a permanent. The card keeps all of it in
// every zone; a search that finds nothing changes nothing.
//
// No simplification.
const woodlandInvestigationClue = "woodland-investigation/clue"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "556c82bf-eb33-4a51-8fe0-15b244ff16d3",
		Name:         "Woodland Investigation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, TutorsLandToHand: 1},
		Grants: []effects.AbilityGrant{{
			Key: woodlandInvestigationClue,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}, Sacrifice this permanent: Draw a card.",
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
				Effect:  effects.NeoB07DrawsCards(1),
			}},
			Text: "{2}, Sacrifice this permanent: Draw a card.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: effects.IsBasicLand,
				Dest:      game.ZoneHand,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Woodland Investigation — a basic land card",
				ThenTail:  ctx.Tail(woodlandInvestigationFound),
			}.Apply(ctx)
		},
	})
}

// woodlandInvestigationFound is "It perpetually becomes a Clue artifact in
// addition to its other types and gains '{2}, Sacrifice this permanent: Draw
// a card.'", told the card found. An on-disk key.
var woodlandInvestigationFound = effects.CardTail("s82-gap7-f127/woodland-investigation-found", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := ctx.Game.PerpetuallyModifyForEffect(id, "Woodland Investigation",
			game.AddTypesMod("Artifact"), game.AddSubtypesMod("Clue"), game.GrantAbilitiesMod(woodlandInvestigationClue)); err != nil {
			return err
		}
	}
	return nil
})
