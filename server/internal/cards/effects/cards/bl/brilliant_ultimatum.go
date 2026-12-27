package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brilliant Ultimatum — Sorcery {W}{W}{U}{U}{U}{B}{B} (Shards of Alara, S82 OLD
// batch 518, #5588):
//
//	"Exile the top five cards of your library. An opponent separates those
//	 cards into two piles. You may play lands and cast spells from one of those
//	 piles. If you cast a spell this way, you cast it without paying its mana
//	 cost."
//
// Boneyard Parley's flow over the exiled cards: the top five go to exile face up
// (so the piles are public), the caster names the opponent who separates them
// (either pile may be empty), and the caster takes one pile. The other pile
// stays exiled. The taken pile is offered whole while the Ultimatum resolves
// (OfferPlayOrCastAmongForEffect, CR 608.2g): the caster plays a land or casts a
// spell from it, one after another, in any order they like, until they stop. A
// land takes a land drop (CR 305.2a) and is played as either of its land faces
// (CR 712.12); with no drop left it is not offered. A card not played then stays
// exiled for good.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a9d58cad-c1c2-4bd2-80f2-da9ce60801df",
		Name:         "Brilliant Ultimatum",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.ExileTopKeyedForEffect(ctx.Controller(), ctx.Controller(), 5, ctx.ItemTail(brilliantUltimatumExiled))
		},
	})
}

// brilliantUltimatumExiled asks for the opponent once the five cards are in
// exile. An on-disk key: never renamed, never reused.
var brilliantUltimatumExiled = effects.CardTail("then/s82-old-b518-brilliant-ultimatum-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	if len(ctx.Opponents()) == 0 {
		// Nobody left to separate them (CR 800.4a): one pile, taken.
		return brilliantUltimatumOffer(ctx, o.IDs)
	}
	return effects.ChoosePlayer{
		Among:    effects.Opponents,
		Question: "Brilliant Ultimatum — choose an opponent to separate these cards into two piles",
		Decides:  true,
		ThenKey:  brilliantUltimatumChosen,
		Carry:    append([]uuid.UUID(nil), o.IDs...),
	}.Apply(ctx)
})

// brilliantUltimatumChosen starts the split with the chosen opponent as the
// splitter. An on-disk key: never renamed, never reused.
var brilliantUltimatumChosen = effects.ChoosePlayerThen("option-pick/s82-old-b518-brilliant-ultimatum-chosen", func(ctx *effects.Context, chosen uuid.UUID, carry []uuid.UUID) error {
	if len(carry) == 0 {
		return nil
	}
	if chosen == uuid.Nil {
		return brilliantUltimatumOffer(ctx, carry)
	}
	return effects.PileSplit{
		Splitter:      chosen,
		Chooser:       ctx.Controller(),
		Owner:         ctx.Controller(),
		SplitQuestion: "Brilliant Ultimatum — separate the cards into two piles",
		PickQuestion:  "Brilliant Ultimatum — choose a pile: you may play its lands and cast its spells without paying their mana costs",
		Cards:         carry,
		ThenTail:      ctx.ItemTail(brilliantUltimatumDealt),
	}.Apply(ctx)
})

// brilliantUltimatumDealt takes the chosen pile; the other stays in exile. An
// on-disk key: never renamed, never reused.
var brilliantUltimatumDealt = effects.PileTail("pile/s82-old-b518-brilliant-ultimatum-dealt", func(ctx *effects.Context, taken, _ []uuid.UUID, _ game.TailOutcome) error {
	return brilliantUltimatumOffer(ctx, taken)
})

// brilliantUltimatumOffer offers the taken pile's lands and spells together,
// to be played and cast in any order as part of the resolution.
func brilliantUltimatumOffer(ctx *effects.Context, pile []uuid.UUID) error {
	effects.OfferFreePlaysFromExile(ctx, "Brilliant Ultimatum", pile)
	return nil
}

// The answer to a land's own question, which the card asked before #9256. Nothing asks it now: it is kept for a game saved
// while one was open. An on-disk key: never renamed, never reused.
var _ = game.RegisterMayCastThen("may-cast/s82-old-b518-brilliant-ultimatum-play-land", func(g *game.Game, r game.MayCastAnswer) error {
	if !r.Accepted || !g.CanPlayLandDuringResolutionForEffect(r.Chooser, r.Card) {
		return nil
	}
	_, err := g.PlayLandDuringResolutionForEffect(r.Chooser, r.Card)
	return err
})
