package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aesthetic Consultation — Instant {B} (Unhinged):
//
//	"Choose an artist. Exile the top six cards of your library, then reveal
//	 cards from the top of your library until you reveal a card with art by
//	 the chosen artist. Put that card in your hand and exile all other cards
//	 revealed this way."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators as the spell resolves. A card has art by an
// artist its printing credits. A library with no such card reveals
// everything left, puts nothing in the hand and exiles it all.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8789d5fa-101c-457a-90ec-5cf067f5289b",
		Name:         "Aesthetic Consultation",
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseArtistThen(ctx, "Aesthetic Consultation — choose an artist", ctx.ItemTail(aestheticConsultationArtistChosen))
			return nil
		},
	})
}

// aestheticConsultationArtistChosen exiles six, then reveals until a card
// with art by the artist. An on-disk key: never renamed, never reused.
var aestheticConsultationArtistChosen = effects.CardTail("then/aesthetic-consultation-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	artist := o.Tail.Word
	if artist == "" {
		return nil
	}
	g, me := ctx.Game, ctx.Controller()
	if _, err := g.MillToZoneForEffect(me, 6, game.ZoneExile); err != nil {
		return err
	}
	run, hit := effects.RevealUntil(ctx, me, func(c game.Card) bool { return game.ArtBy(&c, artist) },
		"Aesthetic Consultation — revealed until a card with art by "+artist)
	if hit != uuid.Nil {
		g.TakeFromLibraryToHandForEffect(me, []uuid.UUID{hit})
	}
	var rest []uuid.UUID
	for _, id := range run {
		if id != hit {
			rest = append(rest, id)
		}
	}
	if len(rest) > 0 {
		g.ExileCardsForEffect(rest)
	}
	return nil
})
