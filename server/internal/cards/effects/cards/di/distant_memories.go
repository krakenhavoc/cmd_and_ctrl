package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Distant Memories — Sorcery {2}{U}{U}:
//
//	"Search your library for a card, exile it, then shuffle. Any
//	 opponent may have you put that card into your hand. If no player
//	 does, you draw three cards."
//
// ADR 0150 §3 (#1903): the offer costs nothing (NoPayment). It goes to
// each opponent in APNAP order from the active player, the caster
// skipped, until one says yes. A yes puts the exiled card into the
// caster's hand; if nobody says yes the card stays in exile and the
// caster draws three. With nothing found, a yes still stops the draw.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "12c78cc4-7fbe-4639-bef7-bf959a0d6d68",
		Name:         "Distant Memories",
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:   ctx.Controller(),
				Dest:     game.ZoneExile,
				Limit:    1,
				Shuffle:  true,
				Reason:   "Distant Memories — search your library for a card to exile",
				ThenTail: ctx.ItemTail(distantMemoriesOfferTail),
			}.Apply(ctx)
		},
	})
}

// distantMemoriesOfferTail is the offer to the opponents, made over the
// card the search exiled. An on-disk key.
var distantMemoriesOfferTail = effects.CardTail("distant-memories/offer", func(ctx *effects.Context, o game.TailOutcome) error {
	return distantMemoriesOffer(ctx, o.IDs)
})

func distantMemoriesOffer(ctx *effects.Context, found []uuid.UUID) error {
	return effects.AnyPlayerPays{
		Pay:          effects.NoPayment(),
		Opponents:    true,
		Question:     "Distant Memories — put the exiled card into its caster's hand, or let them draw three?",
		AcceptLabel:  "Let them have the card",
		DeclineLabel: "Let them draw three",
		Then:         distantMemoriesOutcome,
		Carry:        found,
	}.Apply(ctx)
}

// distantMemoriesOutcome is both answers, keyed (#4264): the exiled cards ride the offer.
var distantMemoriesOutcome = effects.AnyPlayerConsequences("any-player/distant-memories-outcome",
	func(ctx *effects.Context, r game.AnyPlayerAnswer) error {
		for _, id := range r.Carry {
			if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
				continue
			}
			if err := ctx.Game.BounceToHandForEffect(id); err != nil {
				return err
			}
		}
		return nil
	},
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error {
		return effects.DrawCards{Player: ctx.Controller(), N: 3}.Apply(ctx)
	},
	nil)
